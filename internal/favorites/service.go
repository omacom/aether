package favorites

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"aether/internal/platform"
)

// Favorite represents a favorited wallpaper.
type Favorite struct {
	Path string                 `json:"path"`
	Type string                 `json:"type,omitempty"`
	Data map[string]interface{} `json:"data,omitempty"`
}

// wallhavenEntry is the on-disk format for wallhaven favorites.
type wallhavenEntry struct {
	ID         string            `json:"id,omitempty"`
	Path       string            `json:"path"`
	Thumbs     map[string]string `json:"thumbs,omitempty"`
	Resolution string            `json:"resolution,omitempty"`
	FileSize   int64             `json:"file_size,omitempty"`
}

// localEntry is the on-disk format for local favorites.
type localEntry struct {
	Path string `json:"path"`
	Name string `json:"name,omitempty"`
}

// Tests replace these to make a save or a hard link fail.
var (
	writeJSON = platform.WriteJSON[[]json.RawMessage]
	linkFile  = os.Link
)

// errCorrupt marks a favorites file that Aether can read but can't parse.
var errCorrupt = errors.New("the favorites file is damaged")

// Service manages wallpaper favorites with JSON persistence.
type Service struct {
	mu         sync.RWMutex
	configPath string
	favorites  []json.RawMessage // preserve original format
	pathIndex  map[string]int    // path → index into favorites slice
}

// New creates a favorites service that has not loaded the saved list. Use it
// when the next call is Load, List, Toggle or Set, because each one loads it.
func New() *Service {
	return &Service{
		configPath: platform.FavoritesFile(),
		pathIndex:  make(map[string]int),
	}
}

// NewService creates a favorites service and loads existing favorites.
func NewService() *Service {
	s := New()
	if err := s.Load(); err != nil {
		log.Printf("[favorites] %v", err)
	}
	return s
}

// Load loads the saved favorites. It returns an error when the file is there
// but Aether can't load it.
func (s *Service) Load() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.load(nil)
}

// IsFavorite checks if a path is favorited.
func (s *Service) IsFavorite(path string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.pathIndex[path]
	return ok
}

// List loads the saved favorites and returns them. It returns an error when the
// file is there but Aether can't load it.
func (s *Service) List() ([]Favorite, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var result []Favorite
	if err := s.load(func(path string, obj map[string]interface{}) {
		result = append(result, newFavorite(path, obj))
	}); err != nil {
		return nil, err
	}
	return result, nil
}

// Toggle adds or removes a favorite, returning true if now favorited.
func (s *Service) Toggle(path, favType string, data map[string]interface{}) (bool, error) {
	return s.change(path, favType, data, func(starred bool) bool { return !starred })
}

// Set adds or removes a favorite. It does nothing when the saved list already
// has the wanted state.
func (s *Service) Set(path, favType string, data map[string]interface{}, favorite bool) error {
	_, err := s.change(path, favType, data, func(bool) bool { return favorite })
	return err
}

func (s *Service) change(path, favType string, data map[string]interface{}, want func(starred bool) bool) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// The app and the command line each have a service, so hold the lock and
	// start from what's saved now.
	lock, err := platform.LockDir(filepath.Dir(s.configPath))
	if err != nil {
		return false, err
	}
	defer lock.Close()

	// A damaged file keeps the list in memory, and the save keeps a copy of it.
	loadErr := s.load(nil)
	if loadErr != nil && !errors.Is(loadErr, errCorrupt) {
		return false, loadErr
	}
	idx, starred := s.pathIndex[path]
	favorite := want(starred)
	if favorite == starred && loadErr == nil {
		return favorite, nil
	}

	// Change a copy, so that a failed save leaves the list as it was.
	next := append([]json.RawMessage{}, s.favorites...)
	if favorite && !starred {
		raw, err := json.Marshal(s.buildEntry(path, favType, data))
		if err != nil {
			return false, err
		}
		next = append(next, raw)
	} else if !favorite && starred {
		next = slices.Delete(next, idx, idx+1)
	}
	if err := s.save(next, loadErr != nil); err != nil {
		return false, fmt.Errorf("save favorites: %w", err)
	}
	s.favorites = next
	if favorite && !starred {
		s.pathIndex[path] = len(next) - 1
	} else if !favorite && starred {
		delete(s.pathIndex, path)
		for other, i := range s.pathIndex {
			if i > idx {
				s.pathIndex[other] = i - 1
			}
		}
	}
	return favorite, nil
}

// GetAll returns all favorites in a standard format.
func (s *Service) GetAll() []Favorite {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []Favorite
	for _, raw := range s.favorites {
		var obj map[string]interface{}
		if err := json.Unmarshal(raw, &obj); err != nil {
			continue
		}

		path, _ := obj["path"].(string)
		if path == "" {
			continue
		}

		result = append(result, newFavorite(path, obj))
	}
	return result
}

// newFavorite converts a saved entry to the standard format.
func newFavorite(path string, obj map[string]interface{}) Favorite {
	fav := Favorite{Path: path, Data: make(map[string]interface{})}

	if obj["type"] == "github" {
		fav.Type = "github"
		fav.Data["name"] = obj["name"]
	} else if _, ok := obj["id"]; ok {
		// Wallhaven format
		fav.Type = "wallhaven"
		fav.Data["id"] = obj["id"]
		fav.Data["resolution"] = obj["resolution"]
		fav.Data["file_size"] = obj["file_size"]
		if thumbs, ok := obj["thumbs"].(map[string]interface{}); ok {
			if small, ok := thumbs["small"].(string); ok {
				fav.Data["thumbUrl"] = small
			}
		}
	} else if _, ok := obj["name"]; ok {
		// Local format
		fav.Type = "local"
		fav.Data["name"] = obj["name"]
	}

	return fav
}

// Count returns the number of favorites.
func (s *Service) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.favorites)
}

// load replaces the list with the saved one. It keeps the list on an error,
// because a file that can't be loaded says nothing about the favorites. It gives
// each entry of the new list to visit, so that the caller does not parse again.
// visit can be nil.
func (s *Service) load(visit func(path string, obj map[string]interface{})) error {
	data, err := os.ReadFile(s.configPath)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("load favorites: %w", err)
	}
	var entries []json.RawMessage
	if err == nil {
		if err := json.Unmarshal(data, &entries); err != nil {
			return fmt.Errorf("load favorites from %s: %w: %v", s.configPath, errCorrupt, err)
		}
	}
	s.favorites = make([]json.RawMessage, 0, len(entries))
	s.pathIndex = make(map[string]int, len(entries))

	for _, raw := range entries {
		// Handle potential double-encoded strings
		if len(raw) > 0 && raw[0] == '"' {
			var str string
			if err := json.Unmarshal(raw, &str); err == nil {
				// It was a string — parse the inner JSON
				raw = json.RawMessage(str)
			}
		}

		var obj map[string]interface{}
		if err := json.Unmarshal(raw, &obj); err != nil {
			continue
		}

		path, _ := obj["path"].(string)
		if path == "" {
			continue
		}

		// The first entry of a path wins, so that 1 removal removes the path.
		if _, ok := s.pathIndex[path]; ok {
			continue
		}
		s.pathIndex[path] = len(s.favorites)
		s.favorites = append(s.favorites, raw)
		if visit != nil {
			visit(path, obj)
		}
	}
	return nil
}

func (s *Service) save(favorites []json.RawMessage, keepOld bool) error {
	path, err := writeTarget(s.configPath)
	if err != nil {
		return err
	}

	var kept string
	if keepOld {
		// Keep the old file in place until WriteJSON replaces it atomically.
		// Keep the target so the backup survives a write through a symlink.
		target, err := filepath.EvalSymlinks(path)
		if err != nil {
			return err
		}
		kept = fmt.Sprintf("%s.unreadable-%d", target, time.Now().UnixNano())
		if err := linkFile(target, kept); err != nil {
			// Some filesystems have no hard links. A copy keeps the same bytes.
			if err := platform.CopyFile(target, kept); err != nil {
				return fmt.Errorf("keep the damaged file: %w", err)
			}
		}
	}

	if err := writeJSON(path, favorites); err != nil {
		if kept != "" {
			if removeErr := os.Remove(kept); removeErr != nil {
				log.Printf("[favorites] remove %s: %v", kept, removeErr)
			}
		}
		return err
	}
	if kept != "" {
		log.Printf("[favorites] kept the unreadable favorites as %s", kept)
	}
	return nil
}

// writeTarget follows a dangling symlink, so that a save creates its target.
// WriteJSON handles all other paths.
func writeTarget(path string) (string, error) {
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		return path, nil
	}
	// The system stops a lookup after 40 links.
	for range 40 {
		// Don't clean the path: ".." must apply after the links resolve.
		dir, name := filepath.Split(path)
		dir, err := filepath.EvalSymlinks(dir)
		if err != nil {
			return "", err
		}
		path = filepath.Join(dir, name)
		dest, err := os.Readlink(path)
		if err != nil {
			// Not a link. This is the file to create.
			return path, nil
		}
		if !filepath.IsAbs(dest) {
			dest = dir + string(filepath.Separator) + dest
		}
		path = dest
	}
	return "", fmt.Errorf("too many symlinks at %s", path)
}

func (s *Service) buildEntry(path, favType string, data map[string]interface{}) interface{} {
	switch favType {
	case "wallhaven":
		e := wallhavenEntry{Path: path}
		if data != nil {
			if id, ok := data["id"].(string); ok {
				e.ID = id
			}
			if res, ok := data["resolution"].(string); ok {
				e.Resolution = res
			}
			if thumbURL, ok := data["thumbUrl"].(string); ok {
				e.Thumbs = map[string]string{"small": thumbURL}
			}
		}
		return e
	case "local":
		e := localEntry{Path: path}
		if data != nil {
			if name, ok := data["name"].(string); ok {
				e.Name = name
			}
		}
		if e.Name == "" {
			e.Name = filepath.Base(path)
		}
		return e
	case "github":
		name, _ := data["name"].(string)
		return map[string]string{"path": path, "type": "github", "name": name}
	default:
		return map[string]string{"path": path}
	}
}
