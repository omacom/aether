package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"aether/ipc"
)

func TestIsCLIArgs(t *testing.T) {
	tests := []struct {
		args []string
		want bool
	}{
		{[]string{"--list-blueprints"}, true},
		{[]string{"--handle-url", "aether://apply"}, true},
		{[]string{"--generate", "wall.png"}, true},
		{[]string{"status"}, true},
		{[]string{"apply"}, true},
		{[]string{"upgrade"}, true},
		{nil, false},
		{[]string{}, false},
		{[]string{"--tab", "settings"}, false},
		{[]string{"--tab=local"}, false},
		{[]string{"--open", "photo.png"}, false},
		{[]string{"--open=photo.png"}, false},
		{[]string{"foo"}, false},
		{[]string{"-x"}, false},
	}
	for _, tt := range tests {
		if got := isCLIArgs(tt.args); got != tt.want {
			t.Errorf("isCLIArgs(%q) = %v, want %v", tt.args, got, tt.want)
		}
	}
}

func writeSamplePNG(t *testing.T, dir, name string, c color.RGBA) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			img.SetRGBA(x, y, color.RGBA{
				R: uint8((int(c.R) + x*3) % 256),
				G: uint8((int(c.G) + y*3) % 256),
				B: uint8((int(c.B) + (x+y)*2) % 256),
				A: 255,
			})
		}
	}
	path := filepath.Join(dir, name)
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("create sample png: %v", err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatalf("encode sample png: %v", err)
	}
	return path
}

func TestParseGUILaunchArgs(t *testing.T) {
	dir := t.TempDir()
	photo := writeSamplePNG(t, dir, "shot 1.png", color.RGBA{R: 40, G: 120, B: 200, A: 255})
	txt := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(txt, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}

	opts, err := parseGUILaunchArgs([]string{photo})
	if err != nil {
		t.Fatalf("positional image failed: %v", err)
	}
	if opts.initialImage != photo || opts.focusTab != "editor" {
		t.Fatalf("got %+v, want initialImage=%q focusTab=editor", opts, photo)
	}

	opts, err = parseGUILaunchArgs([]string{"--open", "file://" + dir + "/shot%201.png"})
	if err != nil {
		t.Fatalf("file URI failed: %v", err)
	}
	if opts.initialImage != photo {
		t.Fatalf("file URI resolved to %q, want %q", opts.initialImage, photo)
	}

	opts, err = parseGUILaunchArgs([]string{"--open=" + photo, "--tab=local"})
	if err != nil {
		t.Fatalf("--open= with --tab= failed: %v", err)
	}
	if opts.initialImage != photo || opts.focusTab != "local" {
		t.Fatalf("got %+v, want initialImage=%q focusTab=local", opts, photo)
	}

	if _, err := parseGUILaunchArgs([]string{txt}); err == nil {
		t.Fatal("expected error for non-image file")
	}
	if _, err := parseGUILaunchArgs([]string{dir}); err == nil {
		t.Fatal("expected error for directory argument")
	}
	if _, err := parseGUILaunchArgs([]string{filepath.Join(dir, "missing.jpg")}); err == nil {
		t.Fatal("expected error for missing file")
	}
	if _, err := parseGUILaunchArgs([]string{photo, photo}); err == nil {
		t.Fatal("expected error for multiple image arguments")
	}
}

func TestOpenInitialImageAndIPCOpenImage(t *testing.T) {
	dir := t.TempDir()
	first := writeSamplePNG(t, dir, "first.png", color.RGBA{R: 180, G: 60, B: 40, A: 255})
	second := writeSamplePNG(t, dir, "second.png", color.RGBA{R: 30, G: 160, B: 90, A: 255})

	app := NewApp()
	if err := app.openInitialImage(first); err != nil {
		t.Fatalf("openInitialImage failed: %v", err)
	}
	if app.state.WallpaperPath != first {
		t.Fatalf("WallpaperPath = %q, want %q", app.state.WallpaperPath, first)
	}

	app.state.AppOverrides["kitty"] = map[string]string{"red": "#ff0000"}
	if resp := app.HandleIPC(ipc.Request{Cmd: "open-image", Path: first}); !resp.OK {
		t.Fatalf("re-opening same image failed: %s", resp.Error)
	}
	if app.state.AppOverrides["kitty"]["red"] != "#ff0000" {
		t.Fatalf("re-opening same image cleared AppOverrides: %+v", app.state.AppOverrides)
	}

	resp := app.HandleIPC(ipc.Request{Cmd: "open-image", Path: second})
	if !resp.OK {
		t.Fatalf("open-image IPC failed: %s", resp.Error)
	}
	if resp.Wallpaper != second || app.state.WallpaperPath != second {
		t.Fatalf("IPC wallpaper = %q / state = %q, want %q", resp.Wallpaper, app.state.WallpaperPath, second)
	}
	if len(app.state.AppOverrides) != 0 {
		t.Fatalf("opening a different image kept stale AppOverrides: %+v", app.state.AppOverrides)
	}
	if len(resp.Palette) != 16 {
		t.Fatalf("expected 16 palette colors, got %d", len(resp.Palette))
	}

	badResp := app.HandleIPC(ipc.Request{Cmd: "open-image", Path: filepath.Join(dir, "nope.png")})
	if badResp.OK {
		t.Fatal("expected open-image to reject missing file")
	}
	focusResp := app.HandleIPC(ipc.Request{Cmd: "focus"})
	if !focusResp.OK {
		t.Fatalf("focus IPC failed: %s", focusResp.Error)
	}
}
