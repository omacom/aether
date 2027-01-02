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
	// A hidden target must still be scanned when explicitly selected.
	target := filepath.Join(base, ".real-wallpapers")
	nested := filepath.Join(target, "nature")
	hidden := filepath.Join(target, ".hidden")
	linkedSubdirTarget := filepath.Join(base, "other-dir")
	for _, dir := range []string{nested, hidden, linkedSubdirTarget} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	wantNames := []string{"sky.jpg", "..cover.jpg", filepath.Join("nature", "forest.png")}
	for _, name := range wantNames {
		if err := os.WriteFile(filepath.Join(target, name), []byte(name), 0o644); err != nil {
			t.Fatal(err)
		}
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
	if len(wallpapers) != len(wantNames) {
		t.Fatalf("wallpapers = %+v, want %v", wallpapers, wantNames)
	}
	byName := make(map[string]string, len(wallpapers))
	for _, wp := range wallpapers {
		byName[wp.Name] = wp.Path
	}
	for _, name := range wantNames {
		if want := filepath.Join(linkRoot, name); byName[name] != want {
			t.Errorf("path for %q = %q, want %q", name, byName[name], want)
		}
	}
}

func TestScanConfiguredDirFollowsSymlinkedDefaultAndCustomFolders(t *testing.T) {
	for _, tc := range []struct{ folder, image string }{
		{"Wallpapers", "peak.png"},
		{"custom-link", "ocean.webp"},
	} {
		t.Run(tc.folder, func(t *testing.T) {
			home, configHome, target := t.TempDir(), t.TempDir(), t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("XDG_CONFIG_HOME", configHome)
			if err := os.WriteFile(filepath.Join(target, tc.image), []byte("image"), 0o644); err != nil {
				t.Fatal(err)
			}
			link := filepath.Join(home, tc.folder)
			if err := os.Symlink(target, link); err != nil {
				t.Fatal(err)
			}
			if tc.folder != "Wallpapers" {
				writeSettingsJSON(t, configHome, map[string]interface{}{FolderSetting: link})
			}

			wallpapers, err := ScanConfiguredDir()
			if err != nil {
				t.Fatalf("ScanConfiguredDir() error = %v", err)
			}
			if want := filepath.Join(link, tc.image); len(wallpapers) != 1 || wallpapers[0].Path != want {
				t.Fatalf("wallpapers = %+v, want [%s]", wallpapers, want)
			}
		})
	}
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
