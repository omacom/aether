package cli

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aether/internal/platform"
	"aether/internal/wallpaper"
)

func captureStderr(t *testing.T, run func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	original := os.Stderr
	os.Stderr = w
	run()
	os.Stderr = original
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func setupConfiguredWallpaperEnv(t *testing.T, folder string) (home string) {
	t.Helper()
	home = t.TempDir()
	configHome := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", configHome)

	settingsPath := filepath.Join(configHome, "aether", "settings.json")
	if err := platform.WriteJSON(settingsPath, map[string]interface{}{
		wallpaper.FolderSetting: folder,
	}); err != nil {
		t.Fatal(err)
	}
	return home
}

func TestListWallpapersUsesConfiguredFolder(t *testing.T) {
	folder := t.TempDir()
	imagePath := filepath.Join(folder, "sample.png")
	if err := os.WriteFile(imagePath, []byte("png"), 0o644); err != nil {
		t.Fatal(err)
	}
	home := setupConfiguredWallpaperEnv(t, folder)

	var code int
	out := captureStdout(t, func() { code = runListWallpapers(nil) })
	if code != 0 {
		t.Fatalf("runListWallpapers() exit = %d, output %q", code, out)
	}
	if !strings.Contains(out, imagePath) {
		t.Errorf("runListWallpapers() output = %q; want path %q", out, imagePath)
	}
	if _, err := os.Stat(filepath.Join(home, "Wallpapers")); !os.IsNotExist(err) {
		t.Errorf("~/Wallpapers stat error = %v; want not exist", err)
	}

	jsonOut := captureStdout(t, func() { code = runListWallpapers([]string{"--json"}) })
	if code != 0 {
		t.Fatalf("runListWallpapers(--json) exit = %d, output %q", code, jsonOut)
	}
	var payload struct {
		Count      int                       `json:"count"`
		Wallpapers []wallpaper.WallpaperInfo `json:"wallpapers"`
	}
	if err := json.Unmarshal([]byte(jsonOut), &payload); err != nil {
		t.Fatalf("output is not JSON: %v: %q", err, jsonOut)
	}
	if payload.Count != 1 || len(payload.Wallpapers) != 1 || payload.Wallpapers[0].Path != imagePath {
		t.Fatalf("payload = %+v; want 1 wallpaper %q", payload, imagePath)
	}
}

func TestListWallpapersReportsMissingConfiguredFolder(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")
	home := setupConfiguredWallpaperEnv(t, missing)

	var code int
	errOut := captureStderr(t, func() { code = runListWallpapers(nil) })
	if code != 1 {
		t.Fatalf("runListWallpapers() exit = %d; want 1", code)
	}
	if !strings.Contains(errOut, "Failed to scan:") {
		t.Errorf("stderr = %q; want scan error", errOut)
	}
	if _, err := os.Stat(missing); !os.IsNotExist(err) {
		t.Errorf("missing folder stat error = %v; want not exist", err)
	}
	if _, err := os.Stat(filepath.Join(home, "Wallpapers")); !os.IsNotExist(err) {
		t.Errorf("~/Wallpapers stat error = %v; want not exist", err)
	}
}

func TestRandomWallpaperUsesConfiguredFolder(t *testing.T) {
	folder := t.TempDir()
	imagePath := filepath.Join(folder, "sample.png")
	if err := os.WriteFile(imagePath, []byte("png"), 0o644); err != nil {
		t.Fatal(err)
	}
	home := setupConfiguredWallpaperEnv(t, folder)

	var code int
	out := captureStdout(t, func() { code = runRandomWallpaper(nil) })
	if code != 0 {
		t.Fatalf("runRandomWallpaper() exit = %d, output %q", code, out)
	}
	if got := strings.TrimSpace(out); got != imagePath {
		t.Errorf("runRandomWallpaper() output = %q; want %q", got, imagePath)
	}
	if _, err := os.Stat(filepath.Join(home, "Wallpapers")); !os.IsNotExist(err) {
		t.Errorf("~/Wallpapers stat error = %v; want not exist", err)
	}

	jsonOut := captureStdout(t, func() { code = runRandomWallpaper([]string{"--json"}) })
	if code != 0 {
		t.Fatalf("runRandomWallpaper(--json) exit = %d, output %q", code, jsonOut)
	}
	var payload struct {
		Path string `json:"path"`
		Name string `json:"name"`
	}
	if err := json.Unmarshal([]byte(jsonOut), &payload); err != nil {
		t.Fatalf("output is not JSON: %v: %q", err, jsonOut)
	}
	if payload.Path != imagePath || payload.Name != "sample.png" {
		t.Fatalf("payload = %+v; want path %q and name sample.png", payload, imagePath)
	}
}

func TestRandomWallpaperReportsMissingConfiguredFolder(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")
	home := setupConfiguredWallpaperEnv(t, missing)

	var code int
	errOut := captureStderr(t, func() { code = runRandomWallpaper(nil) })
	if code != 1 {
		t.Fatalf("runRandomWallpaper() exit = %d; want 1", code)
	}
	if !strings.Contains(errOut, "Failed to scan:") {
		t.Errorf("stderr = %q; want scan error", errOut)
	}
	if _, err := os.Stat(missing); !os.IsNotExist(err) {
		t.Errorf("missing folder stat error = %v; want not exist", err)
	}
	if _, err := os.Stat(filepath.Join(home, "Wallpapers")); !os.IsNotExist(err) {
		t.Errorf("~/Wallpapers stat error = %v; want not exist", err)
	}
}
