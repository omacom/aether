package wallhaven

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"aether/internal/platform"
	"aether/internal/wallpaper"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type repeatingReader byte

func (r repeatingReader) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = byte(r)
	}
	return len(p), nil
}

type trackedBody struct {
	io.Reader
	read   int64
	closed bool
}

func (b *trackedBody) Read(p []byte) (int, error) {
	n, err := b.Reader.Read(p)
	b.read += int64(n)
	return n, err
}

func (b *trackedBody) Close() error { b.closed = true; return nil }

func TestRejectUnsafeURLsBeforeCache(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	for _, dir := range []string{platform.DownloadDir(), filepath.Join(platform.CacheDir(), "wallhaven-thumbs")} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "image.jpg"), []byte("cached"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	c := NewClient()
	c.http.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		t.Fatal("unsafe input reached HTTP transport")
		return nil, errors.New("unexpected network request")
	})
	for _, rawURL := range []string{
		"", "file:///image.jpg", "http://example.com/image.jpg", "https://user@example.com/image.jpg",
		"https://127.0.0.1/image.jpg", "https://192.168.1.1/image.jpg", "https://[::1]/image.jpg",
		"https://[::ffff:127.0.0.1]/image.jpg", "https://169.254.169.254/image.jpg",
		"https://localhost/image.jpg", "https://host.local/image.jpg", "https://host.internal/image.jpg",
	} {
		for _, call := range []func(string) (string, error){c.ResolveImageURL, c.Download, c.DownloadThumb, c.DownloadFromURL} {
			if _, err := call(rawURL); err == nil {
				t.Errorf("accepted unsafe URL %q", rawURL)
			}
		}
	}
	for _, id := range []string{"", "..", "../search", "abc?apikey=other", "abc/def", "abc#fragment"} {
		if _, err := c.Info(id); err == nil {
			t.Errorf("accepted unsafe wallpaper ID %q", id)
		}
	}
	for _, rawURL := range []string{"https://example.com/", "https://example.com/..", "https://example.com/%5Cname.jpg", "https://example.com/%00name.jpg"} {
		for _, call := range []func(string) (string, error){c.Download, c.DownloadThumb} {
			if _, err := call(rawURL); err == nil {
				t.Errorf("accepted unsafe download filename from %q", rawURL)
			}
		}
	}
}

func TestResolveImageURL(t *testing.T) {
	c := NewClient()
	c.SetAPIKey("a&b")
	calls := 0
	imageURL := "https://w.wallhaven.cc/full/ab/wallhaven-abc123.jpg"
	c.http.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.Hostname() != "wallhaven.cc" || r.URL.Path != "/api/v1/w/abc123" || r.URL.Query().Get("apikey") != "a&b" {
			t.Fatalf("unexpected API request: host %q, path %q", r.URL.Hostname(), r.URL.Path)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"data":{"path":"` + imageURL + `"}}`))}, nil
	})
	for _, rawURL := range []string{imageURL, "https://example.com/wallhaven.cc/w/abc123", "https://wallhaven.cc.example.com/w/abc123", "https://example.com/?url=wallhaven.cc/w/abc123"} {
		if got, err := c.ResolveImageURL(rawURL); err != nil || got != rawURL || calls != 0 {
			t.Fatalf("direct URL resolution: got %q, error %v, requests %d", got, err, calls)
		}
	}
	for _, page := range []string{"https://wallhaven.cc/w/abc123", "https://www.wallhaven.cc/w/abc123/"} {
		if got, err := c.ResolveImageURL(page); err != nil || got != imageURL {
			t.Fatalf("page resolution: got %q, error %v", got, err)
		}
	}
	for _, bad := range []string{"", "http://example.com/image.jpg", "https://127.0.0.1/image.jpg", "https://user@example.com/image.jpg"} {
		imageURL = bad
		if _, err := c.ResolveImageURL("https://wallhaven.cc/w/abc123"); err == nil {
			t.Errorf("accepted unsafe API image path %q", bad)
		}
	}
}

func TestClientUsesSharedRedirectPolicy(t *testing.T) {
	c := NewClient()
	transport := c.http.Transport.(*http.Transport)
	if transport.Proxy != nil || transport.DialContext == nil || c.http.CheckRedirect == nil {
		t.Fatal("wallhaven client must use public HTTP policy")
	}
	for _, target := range []string{"http://example.com/image.jpg", "https://127.0.0.1/image.jpg", "https://host.internal/image.jpg", "https://user@example.com/image.jpg"} {
		calls := 0
		c.http.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
			calls++
			return &http.Response{StatusCode: http.StatusFound, Header: http.Header{"Location": {target}}, Body: io.NopCloser(strings.NewReader("")), Request: r}, nil
		})
		if _, err := c.Search(SearchParams{}); err == nil || calls != 1 {
			t.Fatalf("redirect %q: error %v, requests %d", target, err, calls)
		}
	}
}

func TestAPIBodyBounds(t *testing.T) {
	for _, api := range []struct {
		name    string
		payload string
		call    func(*Client) error
	}{
		{"search", `{"data":[],"meta":{"total":0}}`, func(c *Client) error { _, err := c.Search(SearchParams{}); return err }},
		{"info", `{"data":{"path":"https://example.com/image.jpg"}}`, func(c *Client) error { _, err := c.Info("abc123"); return err }},
		{"resolve", `{"data":{"path":"https://example.com/image.jpg"}}`, func(c *Client) error {
			_, err := c.ResolveImageURL("https://wallhaven.cc/w/abc123")
			return err
		}},
	} {
		for _, tc := range []struct {
			name          string
			status        int
			contentLength int64
			padding       int64
			wantRead      int64
			wantErr       string
		}{
			{"valid", 200, -1, 0, int64(len(api.payload)), ""},
			{"exact limit", 200, maxAPIResponseBytes, maxAPIResponseBytes - int64(len(api.payload)), maxAPIResponseBytes, ""},
			{"streamed overflow", 200, -1, maxAPIResponseBytes * 2, maxAPIResponseBytes + 1, "exceeds"},
			{"advertised overflow", 200, maxAPIResponseBytes + 1, 0, 0, "exceeds"},
			{"error body", 500, -1, maxAPIResponseBytes * 2, maxErrorBytes, "returned 500"},
		} {
			t.Run(api.name+"/"+tc.name, func(t *testing.T) {
				body := &trackedBody{Reader: io.MultiReader(strings.NewReader(api.payload), io.LimitReader(repeatingReader(' '), tc.padding))}
				c := NewClient()
				c.http.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
					return &http.Response{StatusCode: tc.status, Body: body, ContentLength: tc.contentLength}, nil
				})
				err := api.call(c)
				if tc.wantErr == "" && err != nil || tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)) {
					t.Fatalf("error = %v, want %q", err, tc.wantErr)
				}
				if body.read != tc.wantRead || !body.closed {
					t.Fatalf("read %d, closed %v; want %d and closed", body.read, body.closed, tc.wantRead)
				}
				if tc.status != 200 && int64(len(err.Error())) > maxErrorBytes+100 {
					t.Fatal("oversized diagnostic body")
				}
			})
		}
	}
}

func TestDownloadBoundsAndCache(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	for _, tc := range []struct {
		name  string
		limit int64
		call  func(*Client, string) (string, error)
		dir   string
	}{
		{"image", wallpaper.MaxImageBytes, (*Client).Download, platform.DownloadDir()},
		{"thumbnail", maxThumbnailBytes, (*Client).DownloadThumb, filepath.Join(platform.CacheDir(), "wallhaven-thumbs")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := NewClient()
			body := &trackedBody{Reader: strings.NewReader("image data")}
			length := tc.limit + 1
			calls := 0
			c.http.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
				calls++
				return &http.Response{StatusCode: http.StatusOK, Body: body, ContentLength: length}, nil
			})
			const rawURL = "https://w.wallhaven.cc/image.jpg?token=value#fragment"
			if _, err := tc.call(c, rawURL); err == nil || !strings.Contains(err.Error(), "exceeds") || body.read != 0 || !body.closed {
				t.Fatalf("advertised overflow: error %v, read %d, closed %v", err, body.read, body.closed)
			}
			length = -1
			path, err := tc.call(c, rawURL)
			if err != nil || path != filepath.Join(tc.dir, "image.jpg") {
				t.Fatalf("download: path %q, error %v", path, err)
			}
			if data, err := os.ReadFile(path); err != nil || string(data) != "image data" {
				t.Fatalf("download contents: %q, error %v", data, err)
			}
			if cached, err := tc.call(c, rawURL); err != nil || cached != path || calls != 2 {
				t.Fatalf("cache hit: path %q, error %v, requests %d", cached, err, calls)
			}
			// A sparse file tests the cache size check without allocating a huge fixture.
			if err := os.Truncate(path, tc.limit+1); err != nil {
				t.Fatal(err)
			}
			if _, err := tc.call(c, rawURL); err == nil || !strings.Contains(err.Error(), "exceeds") || calls != 2 {
				t.Fatalf("oversized cache: error %v, requests %d", err, calls)
			}
		})
	}
}

func TestRemoteSourcesWithSameFilenameUseDistinctCacheEntries(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	client := NewClient()
	client.http.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(req.URL.Path))}, nil
	})
	one, err := client.Download("https://example.com/one/wall.png")
	if err != nil {
		t.Fatal(err)
	}
	two, err := client.Download("https://example.com/two/wall.png")
	if err != nil {
		t.Fatal(err)
	}
	if one == two {
		t.Fatal("different remote sources share a cache path")
	}
	data, err := os.ReadFile(two)
	if err != nil || string(data) != "/two/wall.png" {
		t.Fatalf("wrong source bytes: %q, %v", data, err)
	}
}

func TestSearchResolutionQuery(t *testing.T) {
	tests := []struct {
		name        string
		params      SearchParams
		wantAtLeast string
		wantExact   string
	}{
		{"minimum", SearchParams{AtLeast: "3840x2160"}, "3840x2160", ""},
		{"exact", SearchParams{Resolutions: "5120x1440"}, "", "5120x1440"},
		{"exact list", SearchParams{Resolutions: "3440x1440,5120x1440"}, "", "3440x1440,5120x1440"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := NewClient()
			var got url.Values
			c.http.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
				got = r.URL.Query()
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(strings.NewReader(`{"data":[],"meta":{"total":0}}`)),
				}, nil
			})
			if _, err := c.Search(tc.params); err != nil {
				t.Fatal(err)
			}
			if value := got.Get("atleast"); value != tc.wantAtLeast {
				t.Errorf("atleast = %q, want %q", value, tc.wantAtLeast)
			}
			if value := got.Get("resolutions"); value != tc.wantExact {
				t.Errorf("resolutions = %q, want %q", value, tc.wantExact)
			}
		})
	}
}

const tagsBody = `{"data":{"id":"abc123","path":"https://w.wallhaven.cc/full/ab/wallhaven-abc123.jpg","tags":[` +
	`{"id":1,"name":"mountains","alias":"","category_id":1,"category":"Nature","purity":"sfw","created_at":"2020-01-01 00:00:00"},` +
	`{"id":2,"name":"sunset","alias":"","category_id":1,"category":"Nature","purity":"sfw","created_at":"2020-01-01 00:00:00"},` +
	`{"id":3,"name":"purple","alias":"","category_id":1,"category":"Nature","purity":"sfw","created_at":"2020-01-01 00:00:00"}]}}`

func TestTagsReturnsNamesInOrder(t *testing.T) {
	c := NewClient()
	c.http.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.String() != "https://wallhaven.cc/api/v1/w/abc123" {
			t.Errorf("unexpected URL %s", r.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(tagsBody))}, nil
	})
	got, err := c.Tags("abc123")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"mountains", "sunset", "purple"}
	if len(got) != 3 || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Fatalf("Tags() = %v, want %v", got, want)
	}
}

func TestTagsRejectsInvalidID(t *testing.T) {
	c := NewClient()
	c.http.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		t.Errorf("no request expected, got %s", r.URL)
		return nil, errors.New("unexpected")
	})
	for _, id := range []string{"", "../x", "a/b", "a b", "a?apikey=1"} {
		if _, err := c.Tags(id); err == nil {
			t.Errorf("Tags(%q): want an error", id)
		}
	}
}

func TestTagsErrorHidesAPIKey(t *testing.T) {
	c := NewClient()
	c.SetAPIKey("sec ret&key")
	c.http.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return nil, errors.New("network down")
	})
	_, err := c.Tags("abc123")
	if err == nil {
		t.Fatal("want an error")
	}
	if strings.Contains(err.Error(), "ret") && strings.Contains(err.Error(), "sec") {
		t.Fatalf("error leaks the API key: %v", err)
	}
}

func TestIsThumbnailURL(t *testing.T) {
	for raw, want := range map[string]bool{
		"https://th.wallhaven.cc/lg/ab/abc123.jpg":     true,
		"https://th.wallhaven.cc:443/small/ab/abc.jpg": true,
		"http://th.wallhaven.cc/lg/ab/abc123.jpg":      false,
		"https://w.wallhaven.cc/full/ab/abc123.jpg":    false,
		"https://wallhaven.cc/lg/ab/abc123.jpg":        false,
		"https://th.wallhaven.cc.evil.com/a.jpg":       false,
		"https://evil.com/th.wallhaven.cc/a.jpg":       false,
		"https://user@th.wallhaven.cc/a.jpg":           false,
		"https://th.wallhaven.cc:8443/a.jpg":           false,
		"https://localhost/a.jpg":                      false,
		"":                                             false,
		"file:///etc/passwd":                           false,
		"https://TH.wallhaven.cc/lg/ab/abc123.jpg":     true,
	} {
		if got := IsThumbnailURL(raw); got != want {
			t.Errorf("IsThumbnailURL(%q) = %v, want %v", raw, got, want)
		}
	}
}

func TestCacheThumbnail(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	c := NewClient()
	calls := 0
	c.http.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("thumb"))}, nil
	})
	const raw = "https://th.wallhaven.cc/lg/ab/abc123.jpg"
	p, err := c.CacheThumbnail(raw)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(platform.CacheDir(), "wallhaven-thumbs")
	if filepath.Dir(p) != dir || strings.Contains(filepath.Base(p), "abc123") || filepath.Ext(p) != ".jpg" {
		t.Fatalf("unexpected cache path %q", p)
	}
	if data, err := os.ReadFile(p); err != nil || string(data) != "thumb" {
		t.Fatalf("contents %q, %v", data, err)
	}
	if again, err := c.CacheThumbnail(raw); err != nil || again != p || calls != 1 {
		t.Fatalf("cache hit: %q %v calls %d", again, err, calls)
	}
	for _, bad := range []string{
		"https://evil.com/a.jpg",
		"https://th.wallhaven.cc/lg/ab/a.php",
		"http://th.wallhaven.cc/lg/ab/a.jpg",
	} {
		if _, err := c.CacheThumbnail(bad); err == nil {
			t.Errorf("CacheThumbnail(%q): want an error", bad)
		}
	}
	if calls != 1 {
		t.Errorf("a refused URL made a request (%d calls)", calls)
	}
}

// pageRecorder returns a client that answers every search with a result set of
// ten pages and records which pages were requested.
func pageRecorder() (*Client, func() []string) {
	var mu sync.Mutex
	var pages []string
	c := NewClient()
	c.http.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		page := r.URL.Query().Get("page")
		mu.Lock()
		pages = append(pages, page)
		mu.Unlock()
		body := `{"data":[{"id":"` + page + `"}],"meta":{"current_page":` + page + `,"last_page":10}}`
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	return c, func() []string {
		slices.Sort(pages)
		got := pages
		pages = nil
		return got
	}
}

func TestSearchMultiPageWithoutStartPage(t *testing.T) {
	c, requested := pageRecorder()
	if _, err := c.SearchMultiPage(SearchParams{}, 3); err != nil {
		t.Fatal(err)
	}
	if got, want := requested(), []string{"1", "2", "3"}; !slices.Equal(got, want) {
		t.Errorf("requested pages %v, want %v", got, want)
	}
}

func TestSearchBatchDoesNotOverlap(t *testing.T) {
	c, requested := pageRecorder()
	for batch, want := range [][]string{{"1", "2"}, {"3", "4"}, {"5", "6"}} {
		result, err := c.SearchBatch(SearchParams{Page: batch + 1}, 2)
		if err != nil {
			t.Fatal(err)
		}
		if got := requested(); !slices.Equal(got, want) {
			t.Errorf("batch %d requested pages %v, want %v", batch+1, got, want)
		}
		if result.Meta.CurrentPage != batch+1 || result.Meta.LastPage != 5 {
			t.Errorf("batch %d meta = %d/%d, want %d/5", batch+1, result.Meta.CurrentPage, result.Meta.LastPage, batch+1)
		}
	}
}

func TestSearchBatchReportsFailedPage(t *testing.T) {
	for _, tc := range []struct {
		name     string
		lastPage string
		wantErr  bool
	}{
		{"inside the results", "10", true},
		{"past the last page", "1", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := NewClient()
			c.http.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
				status := http.StatusOK
				if r.URL.Query().Get("page") == "2" {
					status = http.StatusTooManyRequests
				}
				body := `{"data":[{"id":"a"}],"meta":{"current_page":1,"last_page":` + tc.lastPage + `}}`
				return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
			})
			_, err := c.SearchBatch(SearchParams{Page: 1}, 2)
			if (err != nil) != tc.wantErr {
				t.Errorf("error = %v, want error %v", err, tc.wantErr)
			}
		})
	}
}

// SearchMultiPage takes an API page, so its metadata counts API pages too.
func TestSearchMultiPageReportsStartPage(t *testing.T) {
	c, requested := pageRecorder()
	result, err := c.SearchMultiPage(SearchParams{Page: 2}, 2)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := requested(), []string{"2", "3"}; !slices.Equal(got, want) {
		t.Errorf("requested pages %v, want %v", got, want)
	}
	if result.Meta.CurrentPage != 2 || result.Meta.LastPage != 10 {
		t.Errorf("meta = %d/%d, want 2/10", result.Meta.CurrentPage, result.Meta.LastPage)
	}
}

func TestAPIErrorHidesAPIKey(t *testing.T) {
	const key = "sec ret&key"
	sentinel := errors.New("network down")

	for _, tc := range []struct {
		name string
		call func(*Client) error
	}{
		{"search", func(c *Client) error { _, err := c.Search(SearchParams{Query: "forest"}); return err }},
		{"search multipage", func(c *Client) error { _, err := c.SearchMultiPage(SearchParams{Query: "forest"}, 2); return err }},
		{"search batch", func(c *Client) error { _, err := c.SearchBatch(SearchParams{Page: 1}, 2); return err }},
		{"info", func(c *Client) error { _, err := c.Info("abc123"); return err }},
		{"resolve", func(c *Client) error { _, err := c.ResolveImageURL("https://wallhaven.cc/w/abc123"); return err }},
		{"download from page", func(c *Client) error { _, err := c.DownloadFromURL("https://wallhaven.cc/w/abc123"); return err }},
		{"tags", func(c *Client) error { _, err := c.Tags("abc123"); return err }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := NewClient()
			c.SetAPIKey(key)
			c.http.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
				return nil, sentinel
			})
			err := tc.call(c)
			if err == nil {
				t.Fatal("want an error")
			}
			if !errors.Is(err, sentinel) {
				t.Errorf("error %v does not wrap sentinel", err)
			}
			msg := err.Error()
			if strings.Contains(msg, key) || strings.Contains(msg, url.QueryEscape(key)) || strings.Contains(msg, "sec") && strings.Contains(msg, "ret") {
				t.Fatalf("error leaks the API key: %v", err)
			}
			if !strings.Contains(msg, "apikey=REDACTED") {
				t.Errorf("error %q missing redacted apikey marker", msg)
			}
		})
	}

	t.Run("short key does not corrupt error text", func(t *testing.T) {
		c := NewClient()
		c.SetAPIKey("a")
		c.http.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return nil, errors.New("dial failed")
		})
		_, err := c.Search(SearchParams{})
		if err == nil {
			t.Fatal("want an error")
		}
		msg := err.Error()
		if !strings.Contains(msg, "dial failed") || !strings.Contains(msg, "apikey=REDACTED") {
			t.Fatalf("unexpected error text: %q", msg)
		}
	})

	t.Run("non-200 body redacts echoed apikey param", func(t *testing.T) {
		c := NewClient()
		c.SetAPIKey(key)
		c.http.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusBadGateway,
				Body:       io.NopCloser(strings.NewReader("upstream failed: " + r.URL.String())),
			}, nil
		})
		_, err := c.Info("abc123")
		if err == nil {
			t.Fatal("want an error")
		}
		msg := err.Error()
		if strings.Contains(msg, key) || strings.Contains(msg, url.QueryEscape(key)) {
			t.Fatalf("status error leaks the API key: %v", err)
		}
		if !strings.Contains(msg, "apikey=REDACTED") {
			t.Errorf("status error %q missing redacted apikey marker", msg)
		}
	})

	t.Run("rejected redirect redacts apikey", func(t *testing.T) {
		c := NewClient()
		c.SetAPIKey(key)
		c.http.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusFound,
				Header:     http.Header{"Location": {"https://127.0.0.1/redirect?apikey=" + url.QueryEscape(key)}},
				Body:       io.NopCloser(strings.NewReader("")),
				Request:    r,
			}, nil
		})
		_, err := c.Search(SearchParams{})
		if err == nil {
			t.Fatal("want an error")
		}
		msg := err.Error()
		if strings.Contains(msg, key) || strings.Contains(msg, url.QueryEscape(key)) {
			t.Fatalf("redirect error leaks the API key: %v", err)
		}
		if !strings.Contains(msg, "apikey=REDACTED") {
			t.Errorf("redirect error %q missing redacted apikey marker", msg)
		}
	})

	t.Run("in-flight key rotation still redacts sent key", func(t *testing.T) {
		c := NewClient()
		c.SetAPIKey("first-secret-key")
		c.http.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
			c.SetAPIKey("second-secret-key")
			return nil, sentinel
		})
		_, err := c.Info("abc123")
		if err == nil {
			t.Fatal("want an error")
		}
		msg := err.Error()
		if strings.Contains(msg, "first-secret-key") || strings.Contains(msg, "second-secret-key") {
			t.Fatalf("error leaks API key after rotation: %v", err)
		}
		if !strings.Contains(msg, "apikey=REDACTED") {
			t.Errorf("error %q missing redacted apikey marker", msg)
		}
	})
}

func TestSetAPIKeyConcurrentWithRequests(t *testing.T) {
	c := NewClient()
	c.SetAPIKey("initial-secret")
	c.http.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if strings.HasPrefix(r.URL.Path, "/api/v1/w/") {
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(tagsBody))}, nil
		}
		body := `{"data":[{"id":"1"}],"meta":{"current_page":1,"last_page":2}}`
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
	})

	var wg sync.WaitGroup
	wg.Add(3)
	go func() {
		defer wg.Done()
		for i := range 40 {
			if i%2 == 0 {
				c.SetAPIKey("rotated-secret-a")
			} else {
				c.SetAPIKey("rotated-secret-b")
			}
		}
	}()
	go func() {
		defer wg.Done()
		for range 20 {
			if _, err := c.SearchBatch(SearchParams{Page: 1}, 2); err != nil {
				t.Errorf("SearchBatch() error = %v", err)
			}
		}
	}()
	go func() {
		defer wg.Done()
		for range 20 {
			if _, err := c.Tags("abc123"); err != nil {
				t.Errorf("Tags() error = %v", err)
			}
		}
	}()
	wg.Wait()
}

func TestSearchBatchNormalizesNonPositiveSize(t *testing.T) {
	for _, size := range []int{0, -2} {
		c, requested := pageRecorder()
		result, err := c.SearchBatch(SearchParams{Page: 2}, size)
		if err != nil {
			t.Fatalf("SearchBatch(size=%d) error = %v", size, err)
		}
		if got, want := requested(), []string{"2"}; !slices.Equal(got, want) {
			t.Errorf("SearchBatch(size=%d) requested %v, want %v", size, got, want)
		}
		if result.Meta.CurrentPage != 2 || result.Meta.LastPage != 10 {
			t.Errorf("SearchBatch(size=%d) meta = %d/%d, want 2/10", size, result.Meta.CurrentPage, result.Meta.LastPage)
		}
	}
}

func TestStatusErrorKeepsOnlyPublicResponseBodies(t *testing.T) {
	c := NewClient()
	c.http.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		body := "retry later"
		if key := r.URL.Query().Get("apikey"); key != "" {
			body = strings.Repeat(" ", int(maxErrorBytes)-len("apikey=sample")) + "apikey=" + key
		}
		return &http.Response{StatusCode: http.StatusTooManyRequests, Body: io.NopCloser(strings.NewReader(body))}, nil
	})

	if _, err := c.Search(SearchParams{}); err == nil || !strings.Contains(err.Error(), "returned 429: retry later") {
		t.Fatalf("missing public response detail: %v", err)
	}
	c.SetAPIKey("sample-key")
	if _, err := c.Search(SearchParams{}); err == nil || !strings.Contains(err.Error(), "returned 429") || strings.Contains(err.Error(), "sample") {
		t.Fatal("expected the rate limit status without a partial key")
	}
}
