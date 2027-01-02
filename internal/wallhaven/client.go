package wallhaven

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"aether/internal/platform"
	"aether/internal/wallpaper"
)

const (
	baseURL                   = "https://wallhaven.cc/api/v1"
	maxAPIResponseBytes int64 = 4 << 20
	maxErrorBytes       int64 = 4 << 10
	maxThumbnailBytes   int64 = 5 << 20
)

// Client is an HTTP client for the wallhaven.cc API.
type Client struct {
	http   *http.Client
	mu     sync.RWMutex
	apiKey string
}

// NewClient creates a new wallhaven API client.
func NewClient() *Client {
	client := wallpaper.NewPublicHTTPClient()
	client.Timeout = 30 * time.Second
	return &Client{http: client}
}

// SetAPIKey sets the optional API key used for authenticated requests.
func (c *Client) SetAPIKey(key string) {
	c.mu.Lock()
	c.apiKey = key
	c.mu.Unlock()
}

func (c *Client) getAPIKey() string {
	c.mu.RLock()
	key := c.apiKey
	c.mu.RUnlock()
	return key
}

// Search searches wallhaven.cc with the given params and returns the results.
func (c *Client) Search(params SearchParams) (*SearchResult, error) {
	q := url.Values{}

	if params.Query != "" {
		q.Set("q", params.Query)
	}

	categories := params.Categories
	if categories == "" {
		categories = "111"
	}
	q.Set("categories", categories)

	purity := params.Purity
	if purity == "" {
		purity = "100"
	}
	q.Set("purity", purity)

	sorting := params.Sorting
	if sorting == "" {
		sorting = "date_added"
	}
	q.Set("sorting", sorting)

	order := params.Order
	if order == "" {
		order = "desc"
	}
	q.Set("order", order)

	page := params.Page
	if page < 1 {
		page = 1
	}
	q.Set("page", strconv.Itoa(page))

	if params.AtLeast != "" {
		q.Set("atleast", params.AtLeast)
	}
	if params.Resolutions != "" {
		q.Set("resolutions", params.Resolutions)
	}
	if params.Colors != "" {
		q.Set("colors", params.Colors)
	}
	apiKey := c.getAPIKey()
	if apiKey != "" {
		q.Set("apikey", apiKey)
	}

	reqURL := baseURL + "/search?" + q.Encode()

	var result SearchResult
	if err := c.getJSON(reqURL, apiKey, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// SearchMultiPage fetches numPages consecutive API pages concurrently and merges
// the results. The metadata keeps API page numbers: current_page is the first
// page of the fetch.
func (c *Client) SearchMultiPage(params SearchParams, numPages int) (*SearchResult, error) {
	if numPages <= 1 {
		return c.Search(params)
	}
	// Search treats page 0 as page 1, so start at 1 to keep the pages distinct.
	params.Page = max(params.Page, 1)

	type pageResult struct {
		index  int
		result *SearchResult
		err    error
	}

	ch := make(chan pageResult, numPages)
	for i := 0; i < numPages; i++ {
		go func(idx int) {
			p := params
			p.Page = params.Page + idx
			res, err := c.Search(p)
			ch <- pageResult{index: idx, result: res, err: err}
		}(i)
	}

	results := make([]pageResult, numPages)
	for range results {
		pr := <-ch
		if pr.index == 0 && pr.err != nil {
			return nil, pr.err
		}
		results[pr.index] = pr
	}

	merged := results[0].result
	if merged == nil {
		return nil, fmt.Errorf("wallhaven search failed for first page")
	}
	// Skipping a failed page would lose its results, because the next batch
	// starts after it. A failure past the last page loses nothing.
	for _, pr := range results[1:] {
		if pr.err != nil && params.Page+pr.index <= merged.Meta.LastPage {
			return nil, pr.err
		}
		if pr.result != nil {
			merged.Data = append(merged.Data, pr.result.Data...)
		}
	}

	return merged, nil
}

// SearchBatch returns batch params.Page (1-based) of size API pages each, so
// batch 2 of size 2 holds API pages 3 and 4. The metadata counts batches.
func (c *Client) SearchBatch(params SearchParams, size int) (*SearchResult, error) {
	size = max(size, 1)
	batch := max(params.Page, 1)
	params.Page = (batch-1)*size + 1
	result, err := c.SearchMultiPage(params, size)
	if err != nil {
		return nil, err
	}
	result.Meta.CurrentPage = batch
	result.Meta.LastPage = (result.Meta.LastPage + size - 1) / size
	return result, nil
}

// wallhavenPagePattern matches wallhaven.cc page URLs and extracts the ID.
var wallhavenPagePattern = regexp.MustCompile(`^/w/([a-zA-Z0-9]+)/?$`)
var wallhavenIDPattern = regexp.MustCompile(`^[a-zA-Z0-9]+$`)

// ResolveImageURL resolves a wallhaven page URL (e.g. https://wallhaven.cc/w/j3qv85)
// to the direct image URL by querying the wallhaven API. If the URL is already a
// direct image URL it is returned as-is.
func (c *Client) ResolveImageURL(wallpaperURL string) (string, error) {
	if err := wallpaper.ValidateRemoteURL(wallpaperURL); err != nil {
		return "", err
	}
	u, _ := url.Parse(wallpaperURL)
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	matches := wallhavenPagePattern.FindStringSubmatch(u.Path)
	if (host != "wallhaven.cc" && host != "www.wallhaven.cc") || matches == nil {
		return wallpaperURL, nil
	}

	id := matches[1]
	info, err := c.Info(id)
	if err != nil {
		return "", err
	}

	if info.Path == "" {
		return "", fmt.Errorf("wallhaven API returned no image path for %s", id)
	}
	if err := wallpaper.ValidateRemoteURL(info.Path); err != nil {
		return "", fmt.Errorf("invalid wallhaven image URL: %w", err)
	}
	return info.Path, nil
}

// DownloadFromURL resolves a wallhaven URL (page or direct) and downloads the
// wallpaper. Returns the local file path.
func (c *Client) DownloadFromURL(wallpaperURL string) (string, error) {
	imageURL, err := c.ResolveImageURL(wallpaperURL)
	if err != nil {
		return "", err
	}
	return c.Download(imageURL)
}

// DownloadThumb downloads a wallhaven thumbnail URL into the dedicated cache
// dir under ~/.cache/aether/wallhaven-thumbs and returns the local path. Cached
// hits skip the HTTP round-trip.
func (c *Client) DownloadThumb(thumbURL string) (string, error) {
	destDir := filepath.Join(platform.CacheDir(), "wallhaven-thumbs")
	return c.download(thumbURL, destDir, maxThumbnailBytes)
}

// thumbnailHost is the only host that CacheThumbnail accepts.
const thumbnailHost = "th.wallhaven.cc"

// IsThumbnailURL reports whether raw is an https URL on the wallhaven
// thumbnail host, with no credentials and no custom port.
func IsThumbnailURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil {
		return false
	}
	if strings.ToLower(u.Hostname()) != thumbnailHost {
		return false
	}
	return u.Port() == "" || u.Port() == "443"
}

// CacheThumbnail downloads a wallhaven thumbnail into the thumbnail cache dir
// and returns the local path. The file name comes from a hash of the URL and
// a fixed image extension, never from the remote path. A cached file skips the
// request.
func (c *Client) CacheThumbnail(thumbURL string) (string, error) {
	if !IsThumbnailURL(thumbURL) {
		return "", fmt.Errorf("thumbnail URL must be https on %s", thumbnailHost)
	}
	u, err := url.Parse(thumbURL)
	if err != nil {
		return "", fmt.Errorf("invalid URL: %w", err)
	}
	ext := strings.ToLower(path.Ext(u.Path))
	switch ext {
	case ".jpg", ".jpeg", ".png", ".webp":
	default:
		return "", fmt.Errorf("unsupported thumbnail type")
	}
	sum := sha256.Sum256([]byte(thumbURL))
	dest := filepath.Join(platform.CacheDir(), "wallhaven-thumbs", fmt.Sprintf("t-%x%s", sum[:8], ext))
	client := *c.http
	if err := wallpaper.DownloadFileContext(context.Background(), &client, thumbURL, dest, maxThumbnailBytes); err != nil {
		return "", err
	}
	return dest, nil
}

// Tags returns the tag names of a wallpaper, in the order of the response.
func (c *Client) Tags(id string) ([]string, error) {
	info, err := c.Info(id)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(info.Tags))
	for _, t := range info.Tags {
		if t.Name != "" {
			names = append(names, t.Name)
		}
	}
	return names, nil
}

// Info fetches metadata for a single wallpaper by its wallhaven ID.
func (c *Client) Info(id string) (*WallpaperInfo, error) {
	if !wallhavenIDPattern.MatchString(id) {
		return nil, fmt.Errorf("invalid wallpaper id %q", id)
	}

	apiKey := c.getAPIKey()
	reqURL := baseURL + "/w/" + id
	if apiKey != "" {
		reqURL += "?apikey=" + url.QueryEscape(apiKey)
	}

	var result struct {
		Data WallpaperInfo `json:"data"`
	}
	if err := c.getJSON(reqURL, apiKey, &result); err != nil {
		return nil, err
	}

	return &result.Data, nil
}

// Download downloads a wallpaper image to the local downloads directory.
// Returns the local file path.
func (c *Client) Download(imageURL string) (string, error) {
	return c.DownloadContext(context.Background(), imageURL)
}

// DownloadContext downloads a wallpaper with cancellation and the shared network limits.
func (c *Client) DownloadContext(ctx context.Context, imageURL string) (string, error) {
	return c.downloadContext(ctx, imageURL, platform.DownloadDir(), wallpaper.MaxImageBytes)
}

func (c *Client) download(rawURL, destDir string, maxBytes int64) (string, error) {
	return c.downloadContext(context.Background(), rawURL, destDir, maxBytes)
}

func (c *Client) downloadContext(ctx context.Context, rawURL, destDir string, maxBytes int64) (string, error) {
	if err := wallpaper.ValidateRemoteURL(rawURL); err != nil {
		return "", err
	}
	u, _ := url.Parse(rawURL)
	filename := path.Base(u.Path)
	if filename == "." || filename == ".." || filename == "/" ||
		strings.ContainsAny(filename, "\\\x00") {
		return "", fmt.Errorf("invalid download filename")
	}
	destPath := filepath.Join(destDir, filename)
	host := strings.ToLower(u.Hostname())
	if host != "wallhaven.cc" && !strings.HasSuffix(host, ".wallhaven.cc") {
		sum := sha256.Sum256([]byte(rawURL))
		ext := path.Ext(u.Path)
		if len(ext) > 8 {
			ext = ""
		}
		destPath = filepath.Join(destDir, fmt.Sprintf("%x%s", sum[:8], ext))
	}
	client := *c.http
	if maxBytes == wallpaper.MaxImageBytes {
		client.Timeout = 5 * time.Minute
	}
	if err := wallpaper.DownloadFileContext(ctx, &client, rawURL, destPath, maxBytes); err != nil {
		return "", err
	}
	return destPath, nil
}

func (c *Client) getJSON(reqURL, apiKey string, result any) error {
	resp, err := c.http.Get(reqURL)
	if err != nil {
		return fmt.Errorf("wallhaven API request failed: %w", redactAPIKey(err, apiKey))
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		// An echoed key may be cut short by the read limit or a broken connection.
		if apiKey != "" {
			return fmt.Errorf("wallhaven API returned %d (apikey=REDACTED)", resp.StatusCode)
		}
		body, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBytes))
		return fmt.Errorf("wallhaven API returned %d: %s", resp.StatusCode, body)
	}
	if resp.ContentLength > maxAPIResponseBytes {
		return fmt.Errorf("wallhaven response exceeds %d-byte limit", maxAPIResponseBytes)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxAPIResponseBytes+1))
	if err != nil {
		return fmt.Errorf("failed to read wallhaven response: %w", err)
	}
	if int64(len(body)) > maxAPIResponseBytes {
		return fmt.Errorf("wallhaven response exceeds %d-byte limit", maxAPIResponseBytes)
	}
	if err := json.Unmarshal(body, result); err != nil {
		return fmt.Errorf("failed to decode wallhaven response: %w", err)
	}
	return nil
}

// redactAPIKey strips the Wallhaven API key from transport errors while
// preserving the wrapped underlying error for errors.Is / errors.As.
func redactAPIKey(err error, apiKey string) error {
	if err == nil || apiKey == "" {
		return err
	}
	if urlErr, ok := err.(*url.Error); ok {
		redacted := *urlErr
		redacted.URL = redactURLAPIKey(urlErr.URL, apiKey)
		redacted.Err = redactAPIKey(urlErr.Err, apiKey)
		return &redacted
	}
	msg := err.Error()
	redacted := redactAPIKeyParam(msg, apiKey)
	if redacted == msg {
		return err
	}
	return errors.New(redacted)
}

func redactURLAPIKey(rawURL, apiKey string) string {
	if u, err := url.Parse(rawURL); err == nil && u.RawQuery != "" {
		if q, qErr := url.ParseQuery(u.RawQuery); qErr == nil {
			changed := false
			for k := range q {
				if strings.EqualFold(k, "apikey") {
					q.Set(k, "REDACTED")
					changed = true
				}
			}
			if changed {
				u.RawQuery = q.Encode()
				return u.String()
			}
		}
	}
	return redactAPIKeyParam(rawURL, apiKey)
}

func redactAPIKeyParam(s, apiKey string) string {
	escaped := url.QueryEscape(apiKey)
	pctEncoded := strings.ReplaceAll(escaped, "+", "%20")
	for _, encoded := range []string{escaped, pctEncoded, apiKey} {
		s = strings.ReplaceAll(s, "apikey="+encoded, "apikey=REDACTED")
	}
	return s
}
