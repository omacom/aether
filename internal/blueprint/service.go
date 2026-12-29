package blueprint

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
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
func (s *Service) loadForUpdate() ([]Blueprint, *os.File, error) {
	dir, err := platform.LockDir(s.dir)
	if err != nil {
		return nil, nil, err
	}
	blueprints, err := s.LoadAll()
	if err != nil {
		dir.Close()
		return nil, nil, err
	}
	return blueprints, dir, nil
}

// fileStem makes name the name of 1 file: each path separator becomes "-".
func fileStem(name string) string { return strings.ReplaceAll(name, "/", "-") }

// ExportFileName is the default file name of an export. It keeps the spaces of
// the name. A name with only dots, or no name, gives "blueprint.json".
func ExportFileName(name string) string {
	stem := fileStem(name)
	if strings.Trim(stem, ".") == "" {
		stem = "blueprint"
	}
	return stem + ".json"
}

// LoadAll skips unreadable files. Only reuse a path known to hold the requested name.
func (s *Service) availablePath(stem string, matches []*Blueprint) (string, error) {
	stem = strings.ReplaceAll(fileStem(stem), " ", "-")
	path := filepath.Join(s.dir, stem+".json")
	for i := 2; ; i++ {
		_, err := os.Lstat(path)
		if os.IsNotExist(err) || holds(matches, path) {
			return path, nil
		}
		if err != nil {
			return "", err
		}
		path = filepath.Join(s.dir, fmt.Sprintf("%s_%d.json", stem, i))
	}
}

func holds(matches []*Blueprint, path string) bool {
	return slices.ContainsFunc(matches, func(m *Blueprint) bool { return m.Path == path })
}

// savePath returns the file that Save writes, and whether it replaces one of
// the blueprints with this name. It replaces a single match in place. For legacy
// duplicates, it uses the default filename so we never pick an arbitrary import
// to overwrite.
func (s *Service) savePath(name string, blueprints []Blueprint) (string, bool, error) {
	matches := findNamed(blueprints, name)
	if len(matches) == 1 {
		return matches[0].Path, true, nil
	}
	path, err := s.availablePath(name, matches)
	return path, holds(matches, path), err
}

// Replaces reports whether Save with this name replaces a blueprint.
func (s *Service) Replaces(name string) (bool, error) {
	blueprints, err := s.LoadAll()
	if err != nil {
		return false, err
	}
	_, replaces, err := s.savePath(name, blueprints)
	return replaces, err
}

// Save writes a blueprint under this name. See savePath for the file.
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
	path, _, err := s.savePath(name, blueprints)
	if err != nil {
		return err
	}
	return platform.WriteJSON(path, bp)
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
		files := make([]string, len(matches))
		for i, m := range matches {
			files[i] = m.Path
		}
		return fmt.Errorf("blueprint name %q is ambiguous, these files have it: %s", name, strings.Join(files, ", "))
	}
	if err := os.Remove(matches[0].Path); err != nil {
		return fmt.Errorf("delete blueprint %q: %w", name, err)
	}
	return nil
}

// DeleteFile removes the blueprint with this filename. It accepts only the
// filename of a blueprint that LoadAll returns.
func (s *Service) DeleteFile(filename string) error {
	blueprints, dir, err := s.loadForUpdate()
	if err != nil {
		return err
	}
	defer dir.Close()
	i := slices.IndexFunc(blueprints, func(bp Blueprint) bool { return bp.Filename == filename })
	if i < 0 {
		return fmt.Errorf("blueprint file %q not found", filename)
	}
	if err := os.Remove(blueprints[i].Path); err != nil {
		return fmt.Errorf("delete blueprint file %q: %w", filename, err)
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

	bp.RestoreSource()
	return bp, nil
}

// LoadFile reads one blueprint of the Library, as LoadAll does.
func (s *Service) LoadFile(filename string) (*Blueprint, error) {
	bp, err := s.loadFromFile(filepath.Join(s.dir, filepath.Base(filename)), filepath.Base(filename))
	if err != nil {
		return nil, err
	}
	return &bp, nil
}
