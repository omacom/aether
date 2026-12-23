package blueprint

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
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

// holdsOtherName reports whether the file at path is a blueprint with a
// different name.
func holdsOtherName(blueprints []Blueprint, path, name string) bool {
	for i := range blueprints {
		if blueprints[i].Path == path {
			return !strings.EqualFold(blueprints[i].Name, name)
		}
	}
	return false
}

// Save persists a blueprint to disk. It replaces the blueprint with the same
// name, also when that one came from an import and has another file name. If
// several share the name, it isn't clear which one is meant, so the default
// file is written and the imports stay as they are. A blueprint with another
// name is never replaced.
func (s *Service) Save(name string, bp Blueprint) error {
	bp.Name = name
	bp.Timestamp = time.Now().UnixMilli()
	if err := validateBlueprint(&bp); err != nil {
		return fmt.Errorf("validate blueprint: %w", err)
	}

	blueprints, err := s.LoadAll()
	if err != nil {
		return err
	}
	if found := findNamed(blueprints, name); len(found) == 1 {
		return platform.WriteJSON(found[0].Path, bp)
	}

	// Sanitize filename
	safeName := strings.ReplaceAll(name, "/", "-")
	safeName = strings.ReplaceAll(safeName, " ", "-")
	path := filepath.Join(s.dir, safeName+".json")
	// "Ocean Sky" and "Ocean-Sky" give the same file name.
	for i := 2; holdsOtherName(blueprints, path, name); i++ {
		path = filepath.Join(s.dir, fmt.Sprintf("%s_%d.json", safeName, i))
	}

	return platform.WriteJSON(path, bp)
}

// Delete removes a blueprint by its full, case-insensitive display name.
// Empty or duplicate names are rejected; fuzzy lookup is never used for deletion.
func (s *Service) Delete(name string) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("blueprint name must not be empty")
	}
	blueprints, err := s.LoadAll()
	if err != nil {
		return err
	}
	var match *Blueprint
	for i := range blueprints {
		if strings.EqualFold(blueprints[i].Name, name) {
			if match != nil {
				return fmt.Errorf("blueprint name %q is ambiguous", name)
			}
			match = &blueprints[i]
		}
	}
	if match == nil {
		return fmt.Errorf("blueprint %q not found", name)
	}
	if err := os.Remove(match.Path); err != nil {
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
