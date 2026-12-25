package main

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/jpeg"
	"image/png"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"aether/internal/wallpaper"
	"aether/ipc"
)

func touch(t *testing.T, path string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(tinyGIF), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// Each constant is a 1x1 image. Literal bytes register no decoder, so the tests
// prove that the program registers each decoder.
const (
	tinyGIF  = "GIF89a\x01\x00\x01\x00\x00\x00\x00;"
	tinyBMP  = "Qk06AAAAAAAAADYAAAAoAAAAAQAAAAEAAAABABgAAAAAAAQAAAAAAAAAAAAAAAAAAAAAAAAAAAD/AA=="
	tinyWebP = "UklGRiIAAABXRUJQVlA4IBYAAAAwAQCdASoBAAEADsD+JaQAA3AAAAAA"
)

// fakeHyprctl puts a hyprctl on PATH that logs its arguments and prints reply.
// No test can reach the compositor of the person who runs it.
func fakeHyprctl(t *testing.T, reply string) func() []string {
	t.Helper()
	dir := t.TempDir()
	logPath := filepath.Join(dir, "log")
	script := "#!/bin/sh\necho \"$*\" >> '" + logPath + "'\necho '" + reply + "'\n"
	if err := os.WriteFile(filepath.Join(dir, "hyprctl"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	t.Setenv("HYPRLAND_INSTANCE_SIGNATURE", "test")
	return func() []string {
		data, _ := os.ReadFile(logPath)
		if len(data) == 0 {
			return nil
		}
		return strings.Split(strings.TrimSpace(string(data)), "\n")
	}
}

func TestLaunchImageAcceptsEachImageType(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	for _, name := range []string{
		"a.jpg", "a.jpeg", "a.png", "a.gif", "a.bmp", "a.webp", "UPPER.JPG",
		"with space.png", "bølge 山.png", "sub/inner.png", "file:odd.png",
	} {
		want := touch(t, filepath.Join(dir, name))
		for _, arg := range []string{name, want} {
			got, err := launchImage([]string{arg})
			if err != nil || got != want {
				t.Errorf("launchImage(%q) = %q, %v; want %q", arg, got, err, want)
			}
		}
	}
}

func TestLaunchImageResolvesParentThroughSymlink(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	want := touch(t, filepath.Join(root, "real", "photo.png"))
	if err := os.MkdirAll(filepath.Join(root, "real", "deep"), 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "link")
	if err := os.Symlink(filepath.Join(root, "real", "deep"), link); err != nil {
		t.Fatal(err)
	}
	t.Chdir(link)
	t.Setenv("PWD", link)

	for _, arg := range []string{"../photo.png", link + "/../photo.png"} {
		got, err := launchImage([]string{arg})
		if err != nil || got != want {
			t.Errorf("launchImage(%q) = %q, %v; want %q", arg, got, err, want)
		}
	}
}

func TestLaunchImageRejects(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	touch(t, filepath.Join(dir, "notes.txt"))
	touch(t, filepath.Join(dir, "one.png"))
	touch(t, filepath.Join(dir, "two.png"))
	if err := os.Mkdir(filepath.Join(dir, "folder.png"), 0o755); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		args   []string
		reason string
	}{
		{[]string{"gone.png"}, "cannot open gone.png: no such file"},
		{[]string{""}, "no such file"},
		{[]string{"folder.png"}, "cannot open folder.png: it is a folder"},
		{[]string{dir}, "it is a folder"},
		{[]string{"notes.txt"}, "cannot open notes.txt: unsupported file type"},
		{[]string{"one.png/x.png"}, "not a directory"},
		{[]string{"one.png", "two.png"}, "1 image at a time"},
		{[]string{"locked.png"}, "cannot open locked.png: permission denied"},
	}
	// root can read a file with no permissions.
	if os.Geteuid() == 0 {
		tests = tests[:len(tests)-1]
	} else if err := os.Chmod(touch(t, filepath.Join(dir, "locked.png")), 0); err != nil {
		t.Fatal(err)
	}
	for _, tt := range tests {
		got, err := launchImage(tt.args)
		if got != "" || err == nil || !strings.Contains(err.Error(), tt.reason) {
			t.Errorf("launchImage(%q) = %q, %v; want error %q", tt.args, got, err, tt.reason)
		}
	}
}

func TestCheckImageRejectsFIFOWithoutOpen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pipe.png")
	if err := syscall.Mkfifo(path, 0o644); err != nil {
		t.Fatal(err)
	}
	// An open of a FIFO blocks, so a missing check must not hang the test.
	result := make(chan error, 1)
	go func() { result <- checkImage(path) }()
	select {
	case err := <-result:
		if err == nil || err.Error() != "not a regular file" {
			t.Errorf("checkImage(FIFO) = %v, want not a regular file", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("checkImage opened the FIFO and blocks")
	}
}

func TestLaunchImageWithoutImage(t *testing.T) {
	for _, args := range [][]string{nil, {"--tab", "settings"}, {"--tab"}, {"-x"}} {
		if got, err := launchImage(args); got != "" || err != nil {
			t.Errorf("launchImage(%q) = %q, %v; want no image", args, got, err)
		}
	}
}

func TestCommandWordStaysCommandBesideFileOfSameName(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	words := []string{"upgrade"}
	for word := range ipcCommands {
		words = append(words, word)
	}
	for _, word := range words {
		touch(t, filepath.Join(dir, word))
		if !isCLIArgs([]string{word}) {
			t.Errorf("isCLIArgs(%q) = false, want a command", word)
		}
	}
}

func TestOpenImageIPC(t *testing.T) {
	t.Setenv("HYPRLAND_INSTANCE_SIGNATURE", "")
	dir := t.TempDir()
	photo := touch(t, filepath.Join(dir, "photo.png"))
	// A relative path names a file here, so only the absolute path rule rejects it.
	t.Chdir(dir)
	app := &App{state: newSeededState()}

	if resp := app.HandleIPC(ipc.Request{Cmd: "open-image", Path: photo}); !resp.OK {
		t.Fatalf("open-image: %s", resp.Error)
	}
	// The frontend opens the image, so Go changes no theme state.
	if app.state.WallpaperPath != "" {
		t.Errorf("WallpaperPath = %q, want no change", app.state.WallpaperPath)
	}
	if got := app.TakeOpenImage(); got != photo {
		t.Errorf("TakeOpenImage() = %q, want %q", got, photo)
	}
	if got := app.TakeOpenImage(); got != "" {
		t.Errorf("second TakeOpenImage() = %q, want none", got)
	}

	for _, path := range []string{
		"", "photo.png", dir, filepath.Join(dir, "gone.png"),
		touch(t, filepath.Join(dir, "notes.txt")),
	} {
		if resp := app.HandleIPC(ipc.Request{Cmd: "open-image", Path: path}); resp.OK {
			t.Errorf("open-image %q succeeded, want an error", path)
		}
		if got := app.TakeOpenImage(); got != "" {
			t.Errorf("open-image %q queued %q", path, got)
		}
	}
}

// startRunningWindow serves the IPC socket of a running window in an isolated
// config folder.
func startRunningWindow(t *testing.T, disp ipc.Dispatcher) {
	t.Helper()
	// A socket path has a low length limit, which t.TempDir can pass.
	config, err := os.MkdirTemp("", "ipc")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(config) })
	t.Setenv("XDG_CONFIG_HOME", config)
	srv, err := ipc.NewServer(ipc.DefaultSocketPath(), disp)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { srv.Close() })
}

func TestHandOff(t *testing.T) {
	calls := fakeHyprctl(t, "ok")
	dir := t.TempDir()
	touch(t, filepath.Join(dir, "my photo.png"))
	app := &App{state: newSeededState()}
	app.state.WallpaperPath = "/before.png"
	startRunningWindow(t, app)

	// The second start resolves the path in its own folder.
	t.Chdir(dir)
	image, err := launchImage([]string{"my photo.png"})
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())

	var stderr bytes.Buffer
	if code := handOff([]string{"my photo.png"}, image, &stderr); code != 0 {
		t.Fatalf("handOff with an image = %d, %s", code, &stderr)
	}
	if got, want := app.TakeOpenImage(), filepath.Join(dir, "my photo.png"); got != want {
		t.Errorf("running window got %q, want %q", got, want)
	}

	before := app.state.Snapshot()
	if code := handOff(nil, "", &stderr); code != 0 {
		t.Fatalf("handOff with no argument = %d, %s", code, &stderr)
	}
	if got := app.TakeOpenImage(); got != "" {
		t.Errorf("focus queued %q", got)
	}
	if after := app.state.Snapshot(); after.WallpaperPath != before.WallpaperPath || after.Palette != before.Palette {
		t.Errorf("focus changed the state")
	}
	log := calls()
	if len(log) != 2 || !strings.HasPrefix(log[0], `dispatch hl.dsp.focus({ window = "pid:`) {
		t.Errorf("hyprctl calls = %q, want 1 focus for each start", log)
	}

	// --tab does nothing to a running window, as before.
	stderr.Reset()
	if code := handOff([]string{"--tab", "settings"}, "", &stderr); code != 1 || !strings.Contains(stderr.String(), "already running") {
		t.Errorf("handOff with --tab = %d, %q", code, &stderr)
	}
	if len(calls()) != 2 {
		t.Errorf("--tab moved the focus")
	}
}

func TestHandOffSucceedsWhenFocusFails(t *testing.T) {
	calls := fakeHyprctl(t, "error: no")
	app := &App{state: newSeededState()}
	startRunningWindow(t, app)

	var stderr bytes.Buffer
	if code := handOff(nil, "", &stderr); code != 0 {
		t.Fatalf("handOff = %d, %s", code, &stderr)
	}
	log := calls()
	if len(log) != 2 || !strings.HasPrefix(log[1], "dispatch focuswindow pid:") {
		t.Errorf("hyprctl calls = %q, want the Lua form and then the classic form", log)
	}
}

type oldWindow struct{}

func (oldWindow) HandleIPC(ipc.Request) ipc.Response {
	return ipc.Response{Error: "unknown command"}
}

// A window from an earlier version does not know the new commands.
func TestHandOffToOlderWindow(t *testing.T) {
	startRunningWindow(t, oldWindow{})

	var stderr bytes.Buffer
	if code := handOff(nil, "", &stderr); code != 1 || !strings.Contains(stderr.String(), "already running") {
		t.Errorf("focus = %d, %q", code, &stderr)
	}
	stderr.Reset()
	if code := handOff([]string{"a.png"}, "/a.png", &stderr); code != 1 || !strings.Contains(stderr.String(), "cannot open /a.png") {
		t.Errorf("open = %d, %q", code, &stderr)
	}
}

func TestDesktopEntryOpensImages(t *testing.T) {
	// The release package installs the first file. "make install" installs the
	// second file.
	for _, file := range []string{"build/linux/aether.desktop", "li.oever.aether.desktop"} {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		entry := string(data)
		if !strings.Contains(entry, "\nExec=aether %f\n") {
			t.Errorf("%s: Exec takes no file", file)
		}
		_, types, _ := strings.Cut(entry, "\nMimeType=")
		types, _, _ = strings.Cut(types, "\n")
		if types != "image/jpeg;image/png;image/gif;image/bmp;image/webp;" {
			t.Errorf("%s: MimeType = %q", file, types)
		}
	}
	// Each listed type has a matching extension.
	for _, ext := range []string{".jpeg", ".png", ".gif", ".bmp", ".webp"} {
		if !wallpaper.IsImageFile("a" + ext) {
			t.Errorf("Aether cannot open %s", ext)
		}
	}
}

func TestCheckImageContent(t *testing.T) {
	dir := t.TempDir()
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	var pngData, jpegData bytes.Buffer
	if err := png.Encode(&pngData, img); err != nil {
		t.Fatal(err)
	}
	if err := jpeg.Encode(&jpegData, img, nil); err != nil {
		t.Fatal(err)
	}
	decode := func(s string) []byte {
		data, err := base64.StdEncoding.DecodeString(s)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	random := make([]byte, 4096)
	rand.NewChaCha8([32]byte{}).Read(random)

	app := &App{state: newSeededState()}
	for _, tt := range []struct {
		name  string
		data  []byte
		valid bool
	}{
		{"a.png", pngData.Bytes(), true},
		{"a.jpg", jpegData.Bytes(), true},
		{"a.jpeg", jpegData.Bytes(), true},
		{"a.gif", []byte(tinyGIF), true},
		{"a.bmp", decode(tinyBMP), true},
		{"a.webp", decode(tinyWebP), true},
		{"wrong.jpg", pngData.Bytes(), true},
		{"wrong.png", decode(tinyWebP), true},
		{"zero.jpg", nil, false},
		{"garbage.png", random, false},
	} {
		path := filepath.Join(dir, tt.name)
		if err := os.WriteFile(path, tt.data, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := checkImage(path); (err == nil) != tt.valid {
			t.Errorf("checkImage(%s) = %v, want valid %v", tt.name, err, tt.valid)
		}
		// An error from a drop keeps the current wallpaper.
		if got, err := app.HandleDroppedFiles([]string{path}); (err == nil) != tt.valid || (got == path) != tt.valid {
			t.Errorf("HandleDroppedFiles(%s) = %q, %v; want valid %v", tt.name, got, err, tt.valid)
		}
		if !tt.valid {
			if resp := app.HandleIPC(ipc.Request{Cmd: "open-image", Path: path}); resp.OK || app.TakeOpenImage() != "" {
				t.Errorf("open-image %s queued a damaged file", tt.name)
			}
		}
	}
	// A damaged file does not hide a valid file in the same drop.
	good := filepath.Join(dir, "a.png")
	if got, err := app.HandleDroppedFiles([]string{filepath.Join(dir, "zero.jpg"), good}); got != good || err != nil {
		t.Errorf("mixed drop = %q, %v; want %q", got, err, good)
	}
}
