package wallpaper

import (
	"os"
	"path/filepath"
	"testing"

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
