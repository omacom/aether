package wallpaper

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"aether/internal/platform"
)

func writeSettingsJSON(t *testing.T, configHome string, settings map[string]interface{}) {
	t.Helper()
	path := filepath.Join(configHome, "aether", "settings.json")
	if err := platform.WriteJSON(path, settings); err != nil {
		t.Fatal(err)
	}
}

func TestResolveDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	defaultDir := platform.WallpaperDir()

	tests := []struct {
		name     string
		settings map[string]interface{}
		want     string
	}{
		{
			name:     "nil settings falls back to default",
			settings: nil,
			want:     defaultDir,
		},
		{
			name:     "missing key falls back to default",
			settings: map[string]interface{}{"includeNeovim": true},
			want:     defaultDir,
		},
		{
			name:     "blank value falls back to default",
			settings: map[string]interface{}{FolderSetting: "   "},
			want:     defaultDir,
		},
		{
			name:     "non-string value falls back to default",
			settings: map[string]interface{}{FolderSetting: 42},
			want:     defaultDir,
		},
		{
			name:     "absolute path is trimmed and cleaned",
			settings: map[string]interface{}{FolderSetting: "  /tmp/my-walls//nested/  "},
			want:     "/tmp/my-walls/nested",
		},
		{
			name:     "tilde home prefix expands",
			settings: map[string]interface{}{FolderSetting: "~/Pictures/Wallpapers"},
			want:     filepath.Join(home, "Pictures", "Wallpapers"),
		},
		{
			name:     "bare tilde expands to home",
			settings: map[string]interface{}{FolderSetting: "~"},
			want:     home,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := ResolveDir(tc.settings); got != tc.want {
				t.Errorf("ResolveDir(%v) = %q; want %q", tc.settings, got, tc.want)
			}
		})
	}
}

func TestScanConfiguredDirUsesConfiguredFolder(t *testing.T) {
	home := t.TempDir()
	configHome := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", configHome)

	folder := t.TempDir()
	nested := filepath.Join(folder, "nature")
	if err := os.Mkdir(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	imagePath := filepath.Join(nested, "forest.png")
	if err := os.WriteFile(imagePath, []byte("png"), 0o644); err != nil {
		t.Fatal(err)
	}

	writeSettingsJSON(t, configHome, map[string]interface{}{
		FolderSetting: folder,
	})

	wallpapers, err := ScanConfiguredDir()
	if err != nil {
		t.Fatalf("ScanConfiguredDir() error = %v", err)
	}
	if len(wallpapers) != 1 {
		t.Fatalf("wallpaper count = %d; want 1", len(wallpapers))
	}
	if wallpapers[0].Path != imagePath {
		t.Errorf("wallpaper path = %q; want %q", wallpapers[0].Path, imagePath)
	}
	wantName := filepath.Join("nature", "forest.png")
	if wallpapers[0].Name != wantName {
		t.Errorf("wallpaper name = %q; want %q", wallpapers[0].Name, wantName)
	}
	if _, err := os.Stat(filepath.Join(home, "Wallpapers")); !os.IsNotExist(err) {
		t.Errorf("~/Wallpapers stat error = %v; want not exist", err)
	}
}

func TestScanConfiguredDirReportsMissingConfiguredFolder(t *testing.T) {
	home := t.TempDir()
	configHome := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", configHome)

	missing := filepath.Join(t.TempDir(), "missing")
	writeSettingsJSON(t, configHome, map[string]interface{}{
		FolderSetting: missing,
	})

	if _, err := ScanConfiguredDir(); err == nil {
		t.Fatal("ScanConfiguredDir() error = nil; want error for missing configured folder")
	}
	if _, err := os.Stat(missing); !os.IsNotExist(err) {
		t.Errorf("missing folder stat error = %v; want not exist", err)
	}
	if _, err := os.Stat(filepath.Join(home, "Wallpapers")); !os.IsNotExist(err) {
		t.Errorf("~/Wallpapers stat error = %v; want not exist", err)
	}
}

func TestScanConfiguredDirFallsBackToDefault(t *testing.T) {
	home := t.TempDir()
	configHome := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", configHome)

	defaultDir := filepath.Join(home, "Wallpapers")
	if err := os.MkdirAll(defaultDir, 0o755); err != nil {
		t.Fatal(err)
	}
	imagePath := filepath.Join(defaultDir, "default.jpg")
	if err := os.WriteFile(imagePath, []byte("jpg"), 0o644); err != nil {
		t.Fatal(err)
	}

	wallpapers, err := ScanConfiguredDir()
	if err != nil {
		t.Fatalf("ScanConfiguredDir() error = %v", err)
	}
	if len(wallpapers) != 1 || wallpapers[0].Path != imagePath {
		t.Fatalf("wallpapers = %+v; want [%s]", wallpapers, imagePath)
	}
}

func TestScanDirectoryFollowsSymlinkedRoot(t *testing.T) {
	base := t.TempDir()
	// Hidden target dir name checks that path == walkRoot is not skipped as a hidden directory.
	target := filepath.Join(base, ".real-wallpapers")
	nested := filepath.Join(target, "nature")
	hidden := filepath.Join(target, ".hidden")
	linkedSubdirTarget := filepath.Join(base, "other-dir")
	for _, dir := range []string{nested, hidden, linkedSubdirTarget} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	rootImage := filepath.Join(target, "sky.jpg")
	doubleDotImage := filepath.Join(target, "..cover.jpg")
	nestedImage := filepath.Join(nested, "forest.png")
	if err := os.WriteFile(rootImage, []byte("sky-bytes"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(doubleDotImage, []byte("cover-bytes"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(nestedImage, []byte("forest-bytes"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(hidden, "secret.png"), []byte("hidden"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(linkedSubdirTarget, "extra.png"), []byte("extra"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Symlinked subdirectories inside the root must still be skipped (prevents loops).
	if err := os.Symlink(linkedSubdirTarget, filepath.Join(target, "linked-sub")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(target, "self-loop")); err != nil {
		t.Fatal(err)
	}

	linkRoot := filepath.Join(base, "Wallpapers")
	if err := os.Symlink(target, linkRoot); err != nil {
		t.Fatal(err)
	}

	wallpapers, err := ScanDirectory(linkRoot)
	if err != nil {
		t.Fatalf("ScanDirectory() error = %v", err)
	}
	if len(wallpapers) != 3 {
		t.Fatalf("wallpaper count = %d; want 3 (%+v)", len(wallpapers), wallpapers)
	}

	byName := make(map[string]WallpaperInfo, len(wallpapers))
	for _, wp := range wallpapers {
		byName[wp.Name] = wp
	}

	sky, ok := byName["sky.jpg"]
	if !ok {
		t.Fatalf("missing sky.jpg in %+v", wallpapers)
	}
	if want := filepath.Join(linkRoot, "sky.jpg"); sky.Path != want {
		t.Errorf("sky.Path = %q; want %q", sky.Path, want)
	}

	doubleDot, ok := byName["..cover.jpg"]
	if !ok {
		t.Fatalf("missing ..cover.jpg in %+v", wallpapers)
	}
	if want := filepath.Join(linkRoot, "..cover.jpg"); doubleDot.Path != want {
		t.Errorf("doubleDot.Path = %q; want %q", doubleDot.Path, want)
	}

	forestName := filepath.Join("nature", "forest.png")
	forest, ok := byName[forestName]
	if !ok {
		t.Fatalf("missing %s in %+v", forestName, wallpapers)
	}
	if want := filepath.Join(linkRoot, "nature", "forest.png"); forest.Path != want {
		t.Errorf("forest.Path = %q; want %q", forest.Path, want)
	}
}

func TestScanConfiguredDirFollowsSymlinkedDefaultAndCustomFolders(t *testing.T) {
	t.Run("default ~/Wallpapers symlink", func(t *testing.T) {
		home := t.TempDir()
		configHome := t.TempDir()
		target := filepath.Join(t.TempDir(), "mounted-walls")
		if err := os.MkdirAll(target, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(target, "peak.png"), []byte("png"), 0o644); err != nil {
			t.Fatal(err)
		}
		link := filepath.Join(home, "Wallpapers")
		if err := os.Symlink(target, link); err != nil {
			t.Fatal(err)
		}

		t.Setenv("HOME", home)
		t.Setenv("XDG_CONFIG_HOME", configHome)

		wallpapers, err := ScanConfiguredDir()
		if err != nil {
			t.Fatalf("ScanConfiguredDir() error = %v", err)
		}
		if len(wallpapers) != 1 || wallpapers[0].Path != filepath.Join(link, "peak.png") {
			t.Fatalf("wallpapers = %+v; want [%s]", wallpapers, filepath.Join(link, "peak.png"))
		}
	})

	t.Run("configured folder symlink", func(t *testing.T) {
		home := t.TempDir()
		configHome := t.TempDir()
		target := filepath.Join(t.TempDir(), "nas-walls")
		if err := os.MkdirAll(target, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(target, "ocean.webp"), []byte("webp"), 0o644); err != nil {
			t.Fatal(err)
		}
		link := filepath.Join(t.TempDir(), "custom-link")
		if err := os.Symlink(target, link); err != nil {
			t.Fatal(err)
		}

		t.Setenv("HOME", home)
		t.Setenv("XDG_CONFIG_HOME", configHome)
		writeSettingsJSON(t, configHome, map[string]interface{}{
			FolderSetting: link,
		})

		wallpapers, err := ScanConfiguredDir()
		if err != nil {
			t.Fatalf("ScanConfiguredDir() error = %v", err)
		}
		if len(wallpapers) != 1 || wallpapers[0].Path != filepath.Join(link, "ocean.webp") {
			t.Fatalf("wallpapers = %+v; want [%s]", wallpapers, filepath.Join(link, "ocean.webp"))
		}
	})
}

func TestScanDirectoryHandlesSymlinkedEntries(t *testing.T) {
	dir := t.TempDir()
	external := t.TempDir()

	// Valid symlink to an external regular image file must use target's size and mtime.
	targetImg := filepath.Join(external, "real.png")
	payload := make([]byte, 2048)
	if err := os.WriteFile(targetImg, payload, 0o644); err != nil {
		t.Fatal(err)
	}
	wantMod := time.Unix(1700000000, 0)
	if err := os.Chtimes(targetImg, wantMod, wantMod); err != nil {
		t.Fatal(err)
	}
	validLink := filepath.Join(dir, "linked.png")
	if err := os.Symlink(targetImg, validLink); err != nil {
		t.Fatal(err)
	}

	// Broken symlink with image extension must be skipped.
	if err := os.Symlink(filepath.Join(external, "missing.jpg"), filepath.Join(dir, "broken.jpg")); err != nil {
		t.Fatal(err)
	}

	// Symlink to a directory whose name looks like an image must be skipped.
	subDir := filepath.Join(external, "dir-target")
	if err := os.MkdirAll(subDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(subDir, filepath.Join(dir, "folder.png")); err != nil {
		t.Fatal(err)
	}

	wallpapers, err := ScanDirectory(dir)
	if err != nil {
		t.Fatalf("ScanDirectory() error = %v", err)
	}
	if len(wallpapers) != 1 {
		t.Fatalf("wallpaper count = %d; want 1 (%+v)", len(wallpapers), wallpapers)
	}
	got := wallpapers[0]
	if got.Path != validLink || got.Name != "linked.png" {
		t.Errorf("got path=%q name=%q; want path=%q name=linked.png", got.Path, got.Name, validLink)
	}
	if got.Size != int64(len(payload)) {
		t.Errorf("got size = %d; want target file size %d", got.Size, len(payload))
	}
	if got.ModTime != wantMod.Unix() {
		t.Errorf("got modTime = %d; want target modTime %d", got.ModTime, wantMod.Unix())
	}
}
