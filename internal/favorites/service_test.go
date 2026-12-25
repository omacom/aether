package favorites

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"aether/internal/platform"
)

func TestGitHubFavoritePreservesNameAndTypeAcrossReload(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	service := NewService()
	path := "https://raw.githubusercontent.com/owner/repo/main/wall.png"
	if added, err := service.Toggle(path, "github", map[string]interface{}{"name": "wall.png"}); !added || err != nil {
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
	if added, err := app.Toggle("/app.png", "local", nil); !added || err != nil {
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

func failSaves(t *testing.T) (restore func()) {
	t.Helper()
	write := writeJSON
	restore = func() { writeJSON = write }
	t.Cleanup(restore)
	writeJSON = func(string, []json.RawMessage) error { return errors.New("disk full") }
	return restore
}

func TestFavoritesInMemoryOutliveAFailedSave(t *testing.T) {
	path := writeFavorites(t, `[{"path": "/a.png", "name": "a.png"}]`)
	service := NewService()
	const cut = `[{"pa`
	if err := os.WriteFile(path, []byte(cut), 0o644); err != nil {
		t.Fatal(err)
	}

	restore := failSaves(t)
	if _, err := service.Toggle("/b.png", "local", nil); err == nil {
		t.Fatal("a failed save returned no error")
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != cut {
		t.Fatalf("after a failed save the file is %q, %v", data, err)
	}
	if kept, err := filepath.Glob(path + ".unreadable-*"); err != nil || len(kept) != 0 {
		t.Fatalf("kept = %v, %v; want no file", kept, err)
	}

	restore()
	service.Toggle("/c.png", "local", nil)
	saved := NewService()
	if saved.Count() != 2 || !saved.IsFavorite("/a.png") || saved.IsFavorite("/b.png") {
		t.Fatalf("favorites = %+v", saved.GetAll())
	}
	if kept, err := filepath.Glob(path + ".unreadable-*"); err != nil || len(kept) != 1 {
		t.Fatalf("kept = %v, %v; want one file", kept, err)
	}
}

func TestFailedSaveChangesNothingNowOrLater(t *testing.T) {
	writeFavorites(t, `[{"path":"/old.png"}]`)
	app := NewService()
	restore := failSaves(t)
	if _, err := app.Toggle("/added.png", "local", nil); err == nil {
		t.Fatal("a failed add returned no error")
	}
	if err := app.Set("/old.png", "local", nil, false); err == nil {
		t.Fatal("a failed removal returned no error")
	}
	if app.IsFavorite("/added.png") || !app.IsFavorite("/old.png") {
		t.Fatalf("a failed save changed the list: %+v", app.GetAll())
	}

	restore()
	app.Toggle("/next.png", "local", nil)
	saved := NewService()
	if saved.Count() != 2 || !saved.IsFavorite("/old.png") || !saved.IsFavorite("/next.png") {
		t.Fatalf("favorites = %+v", saved.GetAll())
	}
}

func TestSetKeepsTheStateThatTheUserAskedFor(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	app := NewService()
	NewService().Toggle("/wall.png", "local", nil)

	// The app still shows no star. Its click asks to add.
	if err := app.Set("/wall.png", "local", nil, true); err != nil {
		t.Fatal(err)
	}
	if saved := NewService(); saved.Count() != 1 || !saved.IsFavorite("/wall.png") {
		t.Fatalf("favorites = %+v", saved.GetAll())
	}
	NewService().Toggle("/wall.png", "local", nil)
	if err := app.Set("/wall.png", "local", nil, false); err != nil {
		t.Fatal(err)
	}
	if saved := NewService(); saved.Count() != 0 {
		t.Fatalf("favorites = %+v", saved.GetAll())
	}
}

func TestSaveCreatesTheTargetOfADanglingSymlink(t *testing.T) {
	for name, relative := range map[string]bool{"absolute": false, "relative": true} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("XDG_CONFIG_HOME", t.TempDir())
			link := platform.FavoritesFile()
			target := filepath.Join(filepath.Dir(link), "dotfiles", "favorites.json")
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				t.Fatal(err)
			}
			dest := target
			if relative {
				dest = filepath.Join("dotfiles", "favorites.json")
			}
			if err := os.Symlink(dest, link); err != nil {
				t.Fatal(err)
			}

			if _, err := NewService().Toggle("/new.png", "local", nil); err != nil {
				t.Fatal(err)
			}
			if got, err := os.Readlink(link); err != nil || got != dest {
				t.Fatalf("link = %q, %v", got, err)
			}
			if _, err := os.Stat(target); err != nil || !NewService().IsFavorite("/new.png") {
				t.Fatalf("target = %v", err)
			}
		})
	}
}

func TestRecoveryWithoutHardLinksKeepsTheDamagedFile(t *testing.T) {
	const cut = `[{"path":`
	path := writeFavorites(t, cut)
	link := linkFile
	t.Cleanup(func() { linkFile = link })
	linkFile = func(string, string) error { return errors.New("operation not permitted") }

	if _, err := NewService().Toggle("/new.png", "local", nil); err != nil {
		t.Fatal(err)
	}
	kept, err := filepath.Glob(path + ".unreadable-*")
	if err != nil || len(kept) != 1 {
		t.Fatalf("kept = %v, %v; want one file", kept, err)
	}
	if data, err := os.ReadFile(kept[0]); err != nil || string(data) != cut {
		t.Fatalf("kept %q, %v", data, err)
	}
	if !NewService().IsFavorite("/new.png") {
		t.Fatal("favorite is not saved")
	}
}

func TestOneToggleRemovesAPathThatTheFileHasTwoTimes(t *testing.T) {
	writeFavorites(t, `[{"path":"/a.png"},{"path":"/b.png"},{"path":"/a.png"}]`)
	added, err := NewService().Toggle("/a.png", "local", nil)
	if added || err != nil {
		t.Fatalf("Toggle = %v, %v", added, err)
	}
	if saved := NewService(); saved.Count() != 1 || saved.IsFavorite("/a.png") {
		t.Fatalf("favorites = %+v", saved.GetAll())
	}
}

func TestChangeKeepsTheListAndTheIndexInStep(t *testing.T) {
	// The second entry is a string that holds JSON.
	writeFavorites(t, `[{"path":"/a.png","name":"a"},"{\"path\":\"/b.png\"}",null,{"path":"/c.png","id":"c"}]`)
	service := NewService()
	if service.Count() != 3 {
		t.Fatalf("favorites = %+v", service.GetAll())
	}
	for _, path := range []string{"/b.png", "/d.png"} {
		if _, err := service.Toggle(path, "local", nil); err != nil {
			t.Fatal(err)
		}
		saved := NewService()
		if !reflect.DeepEqual(service.pathIndex, saved.pathIndex) {
			t.Fatalf("index = %v, want %v", service.pathIndex, saved.pathIndex)
		}
		all, err := saved.List()
		if err != nil || !reflect.DeepEqual(all, service.GetAll()) {
			t.Fatalf("List = %+v, %v; want %+v", all, err, service.GetAll())
		}
	}
}

func TestListReportsAFileThatDoesNotLoad(t *testing.T) {
	writeFavorites(t, `[{"pa`)
	if all, err := NewService().List(); err == nil {
		t.Fatalf("List = %+v, want an error", all)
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
	if _, err := NewService().Toggle("/new.png", "local", nil); err == nil {
		t.Fatal("a save onto a directory returned no error")
	}
	if info, err := os.Stat(path); err != nil || !info.IsDir() {
		t.Fatalf("directory replaced: %v, %v", info, err)
	}
}
