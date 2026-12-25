package blueprint

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"aether/internal/platform"
)

// Service manages blueprint persistence.
type Service struct {
	dir string
}

// NewService creates a new blueprint service.
func NewService() *Service {
	dir := platform.BlueprintDir()
	if err := platform.EnsureDir(dir); err != nil {
		log.Printf("[blueprint] ensure dir %s: %v", dir, err)
	}
	return &Service{dir: dir}
}

// LoadAll reads all blueprints from the blueprints directory.
func (s *Service) LoadAll() ([]Blueprint, error) {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read blueprints dir: %w", err)
	}

	var blueprints []Blueprint
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		path := filepath.Join(s.dir, entry.Name())
		bp, err := s.loadFromFile(path, entry.Name())
		if err != nil {
			continue
		}
		blueprints = append(blueprints, bp)
	}
	return blueprints, nil
}

// FindByName finds a blueprint by name (case-insensitive).
func (s *Service) FindByName(name string) (*Blueprint, error) {
	blueprints, err := s.LoadAll()
	if err != nil {
		return nil, err
	}

	if found := findNamed(blueprints, name); len(found) > 0 {
		return found[0], nil
	}

	// Partial filename match
	lower := strings.ToLower(name)
	for i := range blueprints {
		fn := strings.ToLower(strings.TrimSuffix(blueprints[i].Filename, ".json"))
		if strings.Contains(fn, lower) {
			return &blueprints[i], nil
		}
	}

	return nil, nil
}

// findNamed returns the blueprints with this full, case-insensitive name.
func findNamed(blueprints []Blueprint, name string) []*Blueprint {
	var found []*Blueprint
	for i := range blueprints {
		if strings.EqualFold(blueprints[i].Name, name) {
			found = append(found, &blueprints[i])
		}
	}
	return found
}

// A CLI import and a GUI save must choose their names and write under the same lock.
// Closing the directory releases the lock without leaving a lock file behind.
func (s *Service) loadForUpdate() ([]Blueprint, *os.File, error) {
	if err := platform.EnsureDir(s.dir); err != nil {
		return nil, nil, err
	}
	dir, err := os.Open(s.dir)
	if err != nil {
		return nil, nil, err
	}
	if err := syscall.Flock(int(dir.Fd()), syscall.LOCK_EX); err != nil {
		dir.Close()
		return nil, nil, err
	}
	blueprints, err := s.LoadAll()
	if err != nil {
		dir.Close()
		return nil, nil, err
	}
	return blueprints, dir, nil
}

// LoadAll skips unreadable files. Only reuse a path known to hold the requested name.
func (s *Service) writeAvailable(stem string, bp *Blueprint, matches []*Blueprint) (string, error) {
	stem = strings.NewReplacer("/", "-", " ", "-").Replace(stem)
	path := filepath.Join(s.dir, stem+".json")
	for i := 2; ; i++ {
		_, err := os.Lstat(path)
		if os.IsNotExist(err) || slices.ContainsFunc(matches, func(m *Blueprint) bool { return m.Path == path }) {
			break
		}
		if err != nil {
			return "", err
		}
		path = filepath.Join(s.dir, fmt.Sprintf("%s_%d.json", stem, i))
	}
	if err := platform.WriteJSON(path, bp); err != nil {
		return "", err
	}
	return path, nil
}

// Save replaces a single match in place. For legacy duplicates, use the default
// filename so we never pick an arbitrary import to overwrite.
func (s *Service) Save(name string, bp Blueprint) error {
	bp.Name = name
	bp.Timestamp = time.Now().UnixMilli()
	if err := validateBlueprint(&bp); err != nil {
		return fmt.Errorf("validate blueprint: %w", err)
	}

	blueprints, dir, err := s.loadForUpdate()
	if err != nil {
		return err
	}
	defer dir.Close()
	matches := findNamed(blueprints, name)
	if len(matches) == 1 {
		return platform.WriteJSON(matches[0].Path, bp)
	}
	_, err = s.writeAvailable(name, &bp, matches)
	return err
}

// Delete removes a blueprint by its full, case-insensitive display name.
// Empty or duplicate names are rejected; fuzzy lookup is never used for deletion.
func (s *Service) Delete(name string) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("blueprint name must not be empty")
	}
	blueprints, dir, err := s.loadForUpdate()
	if err != nil {
		return err
	}
	defer dir.Close()
	matches := findNamed(blueprints, name)
	if len(matches) == 0 {
		return fmt.Errorf("blueprint %q not found", name)
	}
	if len(matches) > 1 {
		return fmt.Errorf("blueprint name %q is ambiguous", name)
	}
	if err := os.Remove(matches[0].Path); err != nil {
		return fmt.Errorf("delete blueprint %q: %w", name, err)
	}
	return nil
}

// Validate checks a blueprint's structure and color values.
func (s *Service) Validate(bp *Blueprint) bool {
	return validateBlueprint(bp) == nil
}

func (s *Service) loadFromFile(path, filename string) (Blueprint, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Blueprint{}, err
	}

	var bp Blueprint
	if err := json.Unmarshal(data, &bp); err != nil {
		return Blueprint{}, err
	}

	bp.Path = path
	bp.Filename = filename
	if bp.Name == "" {
		bp.Name = strings.TrimSuffix(filename, ".json")
	}
	if err := validateBlueprint(&bp); err != nil {
		return Blueprint{}, err
	}

	return bp, nil
}
