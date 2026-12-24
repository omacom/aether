package favorites

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"aether/internal/platform"
)

func TestGitHubFavoritePreservesNameAndTypeAcrossReload(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	service := NewService()
	path := "https://raw.githubusercontent.com/owner/repo/main/wall.png"
	if !service.Toggle(path, "github", map[string]interface{}{"name": "wall.png"}) {
		t.Fatal("favorite is not added")
	}
	loaded := NewService().GetAll()
	if len(loaded) != 1 || loaded[0].Path != path || loaded[0].Type != "github" || loaded[0].Data["name"] != "wall.png" {
		t.Fatalf("favorite = %+v", loaded)
	}
}

func writeFavorites(t *testing.T, content string) string {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	path := platform.FavoritesFile()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestUnreadableFavoritesAreKeptWhenOneIsAdded(t *testing.T) {
	// Cut off partway, as a full disk leaves it.
	const cut = `[{"path": "/a.png", "name": "a.png"}, {"path": "/b.p`
	path := writeFavorites(t, cut)

	service := NewService()
	service.Toggle("/c.png", "local", nil)
	service.Toggle("/d.png", "local", nil)

	kept, err := filepath.Glob(path + ".unreadable-*")
	if err != nil || len(kept) != 1 {
		t.Fatalf("kept = %v, %v; want one file", kept, err)
	}
	if data, err := os.ReadFile(kept[0]); err != nil || string(data) != cut {
		t.Fatalf("kept %q, %v", data, err)
	}
	if loaded := NewService(); loaded.Count() != 2 || !loaded.IsFavorite("/c.png") {
		t.Fatalf("favorites = %+v", loaded.GetAll())
	}
}

func TestFavoritesKeepWhatAnotherProcessChanged(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	NewService().Toggle("/old.png", "local", nil)

	app, cli := NewService(), NewService()
	cli.Toggle("/cli.png", "local", nil)
	cli.Toggle("/old.png", "local", nil)
	if !app.Toggle("/app.png", "local", nil) {
		t.Fatal("favorite is not added")
	}

	saved := NewService()
	if saved.Count() != 2 || !saved.IsFavorite("/cli.png") || !saved.IsFavorite("/app.png") {
		t.Fatalf("favorites = %+v", saved.GetAll())
	}
}

func TestFavoritesInMemoryOutliveAFileThatBecomesUnreadable(t *testing.T) {
	path := writeFavorites(t, `[{"path": "/a.png", "name": "a.png"}]`)
	service := NewService()
	if err := os.WriteFile(path, []byte(`[{"pa`), 0o644); err != nil {
		t.Fatal(err)
	}
	service.Toggle("/b.png", "local", nil)
	if saved := NewService(); saved.Count() != 2 || !saved.IsFavorite("/a.png") {
		t.Fatalf("favorites = %+v", saved.GetAll())
	}
}

func TestFavoritesInMemoryOutliveAFailedSave(t *testing.T) {
	path := writeFavorites(t, `[{"path": "/a.png", "name": "a.png"}]`)
	service := NewService()
	const cut = `[{"pa`
	if err := os.WriteFile(path, []byte(cut), 0o644); err != nil {
		t.Fatal(err)
	}

	write := writeJSON
	t.Cleanup(func() { writeJSON = write })
	writeJSON = func(string, []json.RawMessage) error { return errors.New("disk full") }
	service.Toggle("/b.png", "local", nil)
	if data, err := os.ReadFile(path); err != nil || string(data) != cut {
		t.Fatalf("after a failed save the file is %q, %v", data, err)
	}

	writeJSON = write
	service.Toggle("/c.png", "local", nil)
	saved := NewService()
	if saved.Count() != 3 || !saved.IsFavorite("/a.png") || !saved.IsFavorite("/b.png") {
		t.Fatalf("favorites = %+v", saved.GetAll())
	}
	if kept, err := filepath.Glob(path + ".unreadable-*"); err != nil || len(kept) != 1 {
		t.Fatalf("kept = %v, %v; want one file", kept, err)
	}
}

func TestRecoverUnreadableFavoritesThroughSymlink(t *testing.T) {
	const cut = `[{"path":`
	target := writeFavorites(t, cut)
	if err := os.Chmod(target, 0o600); err != nil {
		t.Fatal(err)
	}
	link := target + ".link"
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}

	service := NewService()
	service.configPath = link
	service.Toggle("/new.png", "local", nil)
	if dest, err := os.Readlink(link); err != nil || dest != target {
		t.Fatalf("link = %q, %v", dest, err)
	}
	info, err := os.Stat(target)
	if err != nil || info.Mode().Perm() != 0o600 || !NewService().IsFavorite("/new.png") {
		t.Fatalf("replacement = %v, %v", info, err)
	}
	kept, err := filepath.Glob(target + ".unreadable-*")
	if err != nil || len(kept) != 1 {
		t.Fatalf("kept = %v, %v", kept, err)
	}
	if data, err := os.ReadFile(kept[0]); err != nil || string(data) != cut {
		t.Fatalf("backup = %q, %v", data, err)
	}
}

func TestSaveLeavesDirectoryAtFavoritesPathAlone(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	path := platform.FavoritesFile()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatal(err)
	}
	NewService().Toggle("/new.png", "local", nil)
	if info, err := os.Stat(path); err != nil || !info.IsDir() {
		t.Fatalf("directory replaced: %v, %v", info, err)
	}
}

func TestRetryFailedChangesAlongsideNewerFavorites(t *testing.T) {
	writeFavorites(t, `[{"path":"/old.png"}]`)
	app := NewService()
	write := writeJSON
	t.Cleanup(func() { writeJSON = write })
	writeJSON = func(string, []json.RawMessage) error { return errors.New("disk full") }
	app.Toggle("/added.png", "local", nil)
	app.Toggle("/old.png", "local", nil)
	app.Toggle("/cli.png", "local", nil)
	app.Toggle("/cli.png", "local", nil)

	writeJSON = write
	NewService().Toggle("/cli.png", "local", nil)
	app.Toggle("/next.png", "local", nil)
	saved := NewService()
	if saved.Count() != 3 || !saved.IsFavorite("/added.png") || !saved.IsFavorite("/cli.png") || !saved.IsFavorite("/next.png") {
		t.Fatalf("favorites after retry = %+v", saved.GetAll())
	}
}

func TestRetryRestoredFavoriteAfterCLIRemoval(t *testing.T) {
	writeFavorites(t, `[{"path":"/old.png"}]`)
	app := NewService()
	write := writeJSON
	t.Cleanup(func() { writeJSON = write })
	fail := func(string, []json.RawMessage) error { return errors.New("disk full") }

	writeJSON = fail
	app.Toggle("/old.png", "local", nil)
	writeJSON = write
	NewService().Toggle("/old.png", "local", nil)
	writeJSON = fail
	app.Toggle("/old.png", "local", nil)

	writeJSON = write
	app.Toggle("/next.png", "local", nil)
	if !NewService().IsFavorite("/old.png") {
		t.Fatal("lost the star restored after the CLI removal")
	}
}
