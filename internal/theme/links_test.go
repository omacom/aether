package theme

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"aether/internal/omarchy"
)

const privateText = "-----BEGIN OPENSSH PRIVATE KEY----- SECRET"

// picture is a small image that keeps text readable, so that a test can tell
// one wallpaper from another. It has no NUL byte and no newline, so a shell
// script can read it.
func picture(text string) string { return "GIF89a\x01\x01\x01\x01   " + text }

func pngData(t *testing.T) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func gifData(t *testing.T) string {
	t.Helper()
	var out bytes.Buffer
	if err := gif.Encode(&out, image.NewPaletted(image.Rect(0, 0, 2, 2), color.Palette{color.Black}), nil); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

// privateHome fakes the files a link must never bring into a copy.
func privateHome(t *testing.T, home string) {
	t.Helper()
	for _, rel := range []string{".ssh/id_ed25519", ".ssh/sub/deep", ".aws/credentials"} {
		writeWriterTestFile(t, filepath.Join(home, rel), privateText)
	}
}

func symlink(t *testing.T, to, at string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(to, at); err != nil {
		t.Fatal(err)
	}
}

// assertNoSecret fails for a regular file of dir with private content, and for
// a link of dir that leads to one, unless it is in kept.
func assertNoSecret(t *testing.T, dir string, kept ...string) {
	t.Helper()
	err := filepath.WalkDir(dir, func(file string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		rel, err := filepath.Rel(dir, file)
		if err != nil {
			return err
		}
		if entry.Type()&fs.ModeSymlink != 0 {
			if !slices.Contains(kept, filepath.ToSlash(rel)) {
				t.Errorf("%s: unexpected link %s", dir, rel)
			}
			return nil
		}
		data, err := os.ReadFile(file)
		if bytes.Contains(data, []byte("SECRET")) {
			t.Errorf("%s holds private content in %s", dir, rel)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func assertLink(t *testing.T, at, to string) {
	t.Helper()
	if got, err := os.Readlink(at); err != nil || got != to {
		t.Errorf("%s: link %q, err %v; want a link to %q", at, got, err, to)
	}
}

func assertGone(t *testing.T, at string) {
	t.Helper()
	if _, err := os.Lstat(at); !os.IsNotExist(err) {
		t.Errorf("%s is there, err %v", at, err)
	}
}

func assertNames(t *testing.T, names []string, want ...string) {
	t.Helper()
	for _, name := range want {
		if !slices.Contains(names, name) {
			t.Errorf("%q is not named in %v", name, names)
		}
	}
}

func linkState(t *testing.T, name string) (*ThemeDocument, *ThemeState) {
	t.Helper()
	doc, err := LoadThemeDocument(name)
	if err != nil {
		t.Fatal(err)
	}
	return doc, editorState(t, doc)
}

func exportTheme(t *testing.T, state *ThemeState) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), "omarchy-out-theme")
	if err := testWriter().GenerateOmarchyV4Only(state, Settings{}, out); err != nil {
		t.Fatal(err)
	}
	return out
}

// A theme from a zip file has no .git: its links must not bring private files
// into a copy.
func TestCopyOfATrustedThemeLeavesOutsideLinksOut(t *testing.T) {
	home := supportsThemeToml(t)
	privateHome(t, home)
	dir := makeTheme(t, "zip", map[string]string{"theme.toml": handTheme, "backgrounds/a.png": picture("pixels"), "cursors/index.theme": "c"})
	symlink(t, "../../../../.ssh/id_ed25519", filepath.Join(dir, "cursor.png"))
	symlink(t, "../../../../.ssh", filepath.Join(dir, "icons"))
	symlink(t, "../../../../../.aws/credentials", filepath.Join(dir, "backgrounds", "b.png"))
	symlink(t, "../../../../../.aws/credentials", filepath.Join(dir, "backgrounds", "c.gif"))
	symlink(t, "..", filepath.Join(dir, "up"))
	// A chain, and a folder inside the theme that holds a link out of it.
	symlink(t, "hop", filepath.Join(dir, "chain"))
	symlink(t, filepath.Join(home, ".ssh", "id_ed25519"), filepath.Join(dir, "hop"))
	symlink(t, filepath.Join(home, ".ssh", "id_ed25519"), filepath.Join(dir, "cursors", "key"))
	symlink(t, filepath.Join(dir, "cursors"), filepath.Join(dir, "pointers"))

	_, state := linkState(t, "zip")
	plan := planFor(t, state, Settings{}, "", true)
	assertNames(t, plan.LinksLeftOut, "cursor.png", "icons", "backgrounds/b.png", "backgrounds/c.gif", "up", "chain", "hop", "cursors/key", "pointers/key")
	if len(plan.LeftOut) != 0 {
		t.Errorf("a theme that is the user's own says %v came from someone else", plan.LeftOut)
	}
	out := exportTheme(t, state)
	assertNoSecret(t, out)
	assertWriterTestFile(t, filepath.Join(out, "pointers", "index.theme"), "c")

	// A state that names the linked files itself, as a blueprint can.
	state.WallpaperPath = filepath.Join(dir, "backgrounds", "b.png")
	state.AdditionalImages = []string{filepath.Join(dir, "backgrounds", "c.gif")}
	state.WallpaperBlur = true
	assertNoSecret(t, exportTheme(t, state))
}

// colors.toml went into a copy as it was, also for a cloned theme.
func TestLinkedColorsTomlIsNotCopied(t *testing.T) {
	for _, clone := range []bool{true, false} {
		home := supportsThemeToml(t)
		privateHome(t, home)
		files := map[string]string{"theme.toml": handTheme}
		if clone {
			files[".git/HEAD"] = "x"
		}
		dir := makeTheme(t, "cl", files)
		// The colors of the theme itself, so that the text would be reused.
		_, state := linkState(t, "cl")
		colors := filepath.Join(home, "elsewhere.toml")
		writeWriterTestFile(t, colors, string(mustRead(t, filepath.Join(exportTheme(t, state), "colors.toml")))+"# SECRET\n")
		symlink(t, colors, filepath.Join(dir, "colors.toml"))
		_, state = linkState(t, "cl")
		assertNoSecret(t, exportTheme(t, state))
	}
}

func TestLinkedThemeTomlIsRefused(t *testing.T) {
	home := supportsThemeToml(t)
	file := filepath.Join(home, "private.toml")
	writeWriterTestFile(t, file, handTheme+"# SECRET\n")
	symlink(t, file, filepath.Join(omarchy.UserThemesDir(), "linked", "theme.toml"))
	if _, err := LoadThemeDocument("linked"); err == nil {
		t.Fatal("loaded a theme.toml from outside the theme")
	}
}

// The wallpapers of the user's own theme can be linked from elsewhere.
func TestLinkedWallpapersOfATrustedThemeAreCopied(t *testing.T) {
	home := supportsThemeToml(t)
	privateHome(t, home)
	pictures := filepath.Join(home, "Pictures")
	writeWriterTestFile(t, filepath.Join(pictures, "one.png"), pngData(t))
	writeWriterTestFile(t, filepath.Join(pictures, "walls", "two.png"), pngData(t))
	writeWriterTestFile(t, filepath.Join(pictures, "walls", "anim.gif"), gifData(t))
	writeWriterTestFile(t, filepath.Join(pictures, "walls", "notes.png"), privateText)
	writeWriterTestFile(t, filepath.Join(pictures, "walls", ".hidden.png"), pngData(t))
	writeWriterTestFile(t, filepath.Join(pictures, "walls", "light", "nested.png"), pngData(t))

	one := makeTheme(t, "one", map[string]string{"theme.toml": handTheme})
	symlink(t, filepath.Join(pictures, "one.png"), filepath.Join(one, "backgrounds", "one.png"))
	_, state := linkState(t, "one")
	assertWriterTestFile(t, filepath.Join(exportTheme(t, state), "backgrounds", "one.png"), pngData(t))

	many := makeTheme(t, "many", map[string]string{"theme.toml": handTheme})
	symlink(t, filepath.Join(pictures, "walls"), filepath.Join(many, "backgrounds"))
	doc, state := linkState(t, "many")
	assertNames(t, doc.LinksLeftOut, "backgrounds/notes.png", "backgrounds/light/nested.png")
	plan := planFor(t, state, Settings{}, "", true)
	assertNames(t, plan.LinksLeftOut, "backgrounds/notes.png", "backgrounds/light")
	out := exportTheme(t, state)
	assertNoSecret(t, out)
	assertWriterTestFile(t, filepath.Join(out, "backgrounds", "two.png"), pngData(t))
	assertWriterTestFile(t, filepath.Join(out, "backgrounds", "anim.gif"), gifData(t))
	for _, name := range []string{".hidden.png", "light", "notes.png"} {
		assertGone(t, filepath.Join(out, "backgrounds", name))
	}
}

// Both folders of a layered theme count as inside, also when the system theme
// is reached through a link.
func TestLinksBetweenTheLayersOfATheme(t *testing.T) {
	home := supportsThemeToml(t)
	real := filepath.Join(home, "system-themes", "both")
	writeWriterTestFile(t, filepath.Join(real, "theme.toml"), handTheme)
	writeWriterTestFile(t, filepath.Join(real, "fonts", "a.ttf"), "font")
	symlink(t, filepath.Join(home, "system-themes"), filepath.Join(home, "omarchy", "themes"))
	symlink(t, "fonts/a.ttf", filepath.Join(real, "a-link"))
	user := makeTheme(t, "both", map[string]string{"cursors/index.theme": "c"})
	symlink(t, filepath.Join(real, "fonts", "a.ttf"), filepath.Join(user, "b.ttf"))

	_, state := linkState(t, "both")
	if plan := planFor(t, state, Settings{}, "", true); len(plan.LinksLeftOut)+len(plan.LeftOut) != 0 {
		t.Errorf("links inside the theme are named: %v %v", plan.LinksLeftOut, plan.LeftOut)
	}
	out := exportTheme(t, state)
	assertWriterTestFile(t, filepath.Join(out, "b.ttf"), "font")
	assertLink(t, filepath.Join(out, "a-link"), "fonts/a.ttf")
}

// A save of a theme in place keeps the user's links, and the notice agrees.
func TestSaveInPlaceKeepsLinks(t *testing.T) {
	for _, clone := range []bool{true, false} {
		home := supportsThemeToml(t)
		privateHome(t, home)
		pictures := filepath.Join(home, "Pictures")
		writeWriterTestFile(t, filepath.Join(pictures, "walls", "two.png"), pngData(t))
		files := map[string]string{"theme.toml": handTheme, ".aether-managed": "aether\n"}
		if clone {
			files[".git/HEAD"] = "x"
		}
		dir := makeTheme(t, "mine", files)
		walls := filepath.Join(pictures, "walls")
		symlink(t, walls, filepath.Join(dir, "backgrounds"))
		key := filepath.Join(home, ".ssh", "id_ed25519")
		symlink(t, key, filepath.Join(dir, "cursor.png"))

		_, state := linkState(t, "mine")
		plan := planFor(t, state, Settings{}, "mine", false)
		// A clone loses its [neovim] section, and nothing that stays on disk.
		named := slices.DeleteFunc(plan.LeftOut, func(name string) bool { return strings.HasPrefix(name, "[") })
		if len(named)+len(plan.LinksLeftOut) != 0 {
			t.Errorf("clone=%v: a save that keeps the links names %v %v", clone, plan.LeftOut, plan.LinksLeftOut)
		}
		saveTo(t, state, "mine")
		assertLink(t, filepath.Join(dir, "backgrounds"), walls)
		assertLink(t, filepath.Join(dir, "cursor.png"), key)
		assertNoSecret(t, dir, "backgrounds", "cursor.png")
		assertNoSecret(t, walls)

		// A new wallpaper goes beside the linked ones, never into their folder.
		added := filepath.Join(home, "new.png")
		writeWriterTestFile(t, added, picture("new pixels"))
		_, state = linkState(t, "mine")
		state.WallpaperPath = added
		saveTo(t, state, "mine")
		assertWriterTestFile(t, filepath.Join(dir, "backgrounds", "dark", "new.png"), picture("new pixels"))
		assertGone(t, filepath.Join(walls, "new.png"))
		assertLink(t, filepath.Join(dir, "backgrounds", "two.png"), filepath.Join(walls, "two.png"))
		assertNoSecret(t, walls)
	}
}

func TestSaveInPlaceKeepsALinkedWallpaper(t *testing.T) {
	home := supportsThemeToml(t)
	picture := filepath.Join(home, "Pictures", "one.png")
	writeWriterTestFile(t, picture, pngData(t))
	dir := makeTheme(t, "mine", map[string]string{"theme.toml": handTheme, ".aether-managed": "aether\n"})
	symlink(t, picture, filepath.Join(dir, "backgrounds", "one.png"))
	_, state := linkState(t, "mine")
	saveTo(t, state, "mine")
	// The two palettes share it, so it may move to a mode folder, as a link.
	_, state = linkState(t, "mine")
	other := filepath.Join(home, "light.png")
	writeWriterTestFile(t, other, pngData(t))
	state.OtherMode.WallpaperPath, state.OtherMode.AdditionalImages = other, nil
	saveTo(t, state, "mine")
	assertGone(t, filepath.Join(dir, "backgrounds", "one.png"))
	assertLink(t, filepath.Join(dir, "backgrounds", "dark", "one.png"), picture)
	assertWriterTestFile(t, picture, pngData(t))
}

// A planted link of a wallpaper folder is not written through.
func TestWallpaperSaveDoesNotWriteThroughALink(t *testing.T) {
	home := supportsThemeToml(t)
	rc := filepath.Join(home, ".bashrc")
	writeWriterTestFile(t, rc, "ORIGINAL")
	dir := makeTheme(t, "nice", map[string]string{"theme.toml": handTheme, ".aether-managed": "aether\n", ".git/HEAD": "x", "backgrounds/light/l.png": picture("img")})
	symlink(t, rc, filepath.Join(dir, "backgrounds", "dark", "x.gif"))
	_, state := linkState(t, "nice")
	wallpaper := filepath.Join(home, "pics", "x.gif")
	writeWriterTestFile(t, wallpaper, picture("GIF CONTENT"))
	state.WallpaperPath = wallpaper
	saveTo(t, state, "nice")
	assertWriterTestFile(t, rc, "ORIGINAL")
}

func TestGenerateIntoAThemeDoesNotWriteThroughALink(t *testing.T) {
	home := supportsThemeToml(t)
	rc := filepath.Join(home, ".bashrc")
	writeWriterTestFile(t, rc, "ORIGINAL")
	dir := makeTheme(t, "nice", map[string]string{"theme.toml": handTheme})
	symlink(t, rc, filepath.Join(dir, "kitty.conf"))
	symlink(t, rc, filepath.Join(dir, "light.mode"))
	state := NewThemeState()
	state.LightMode = true
	if err := testWriter().GenerateOnly(state, Settings{}, dir); err != nil {
		t.Fatal(err)
	}
	assertWriterTestFile(t, rc, "ORIGINAL")
	if strings.Contains(string(mustRead(t, filepath.Join(dir, "kitty.conf"))), "ORIGINAL") {
		t.Error("kitty.conf was not written")
	}
}

func mustRead(t *testing.T, file string) []byte {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// The aether folder and --generate write where a theme could have left links.
func TestLinkedBackgroundsOfAnOutputFolderAreNotRead(t *testing.T) {
	home := supportsThemeToml(t)
	privateHome(t, home)
	out := filepath.Join(home, "out")
	symlink(t, "../.ssh", filepath.Join(out, "backgrounds"))
	wallpaper := filepath.Join(home, "wall.png")
	writeWriterTestFile(t, wallpaper, pngData(t))
	state := NewThemeState()
	state.WallpaperPath = wallpaper
	if err := testWriter().GenerateOnly(state, Settings{}, out); err != nil {
		t.Fatal(err)
	}
	assertNoSecret(t, out, "backgrounds/id_ed25519", "backgrounds/sub")
	assertWriterTestFile(t, filepath.Join(out, "backgrounds", "wall.png"), pngData(t))
	assertGone(t, filepath.Join(home, ".ssh", "wall.png"))
}

// The wallpaper folder can be a link to another folder of the theme.
func TestCopyOfAThemeWithABackgroundsLinkInside(t *testing.T) {
	supportsThemeToml(t)
	dir := makeTheme(t, "art", map[string]string{"theme.toml": handTheme, "art/a.png": picture("pixels")})
	symlink(t, "art", filepath.Join(dir, "backgrounds"))
	_, state := linkState(t, "art")
	out := exportTheme(t, state)
	assertWriterTestFile(t, filepath.Join(out, "backgrounds", "a.png"), picture("pixels"))
}

// The name of a wallpaper says nothing about its content. No write takes a file
// that is not a picture or a video. A main wallpaper like that refuses the write,
// which leaves no theme.
func TestWritesRefuseAWallpaperThatIsNotAnImage(t *testing.T) {
	home := setupWriterTestEnv(t)
	secret := filepath.Join(home, "id_rsa")
	writeWriterTestFile(t, secret, "PRIVATE KEY")
	disguised := filepath.Join(home, "key.png")
	if err := os.Symlink(secret, disguised); err != nil {
		t.Fatal(err)
	}
	good := filepath.Join(home, "good.png")
	writeWriterTestFile(t, good, pngData(t))

	writer := NewWriter(omarchyV4TestTemplates, "testdata/v4")
	for _, file := range []string{secret, disguised} {
		for name, state := range map[string]*ThemeState{
			"main":     {WallpaperPath: file},
			"original": {OriginalWallpaperPath: file},
		} {
			full := NewThemeState()
			full.WallpaperPath, full.AdditionalImages = state.WallpaperPath, state.AdditionalImages
			full.OriginalWallpaperPath = state.OriginalWallpaperPath
			target := filepath.Join(omarchy.UserThemesDir(), "mine")
			err := writer.GenerateOmarchyV4Only(full, Settings{}, target)
			if err == nil || !strings.Contains(err.Error(), "not an image or a video") {
				t.Errorf("%s %s: export = %v", name, filepath.Base(file), err)
			}
			assertGone(t, target)
			if err := writer.GenerateOnly(full, Settings{}, filepath.Join(home, "out")); err == nil {
				t.Errorf("%s %s: generate took the file", name, filepath.Base(file))
			}
			assertNoSecret(t, filepath.Join(home, "out"))
		}
	}

	// An additional image like that stays out, and the write goes on.
	for _, file := range []string{secret, disguised} {
		full := NewThemeState()
		full.WallpaperPath, full.AdditionalImages = good, []string{file}
		target := filepath.Join(omarchy.UserThemesDir(), "extra-"+filepath.Base(file))
		if err := writer.GenerateOmarchyV4Only(full, Settings{}, target); err != nil {
			t.Fatalf("additional %s: export = %v", filepath.Base(file), err)
		}
		assertNoSecret(t, target)
		assertGone(t, filepath.Join(target, "backgrounds", filepath.Base(file)))
		out := filepath.Join(home, "out-"+filepath.Base(file))
		if err := writer.GenerateOnly(full, Settings{}, out); err != nil {
			t.Fatalf("additional %s: generate = %v", filepath.Base(file), err)
		}
		assertNoSecret(t, out)
		assertGone(t, filepath.Join(out, "backgrounds", filepath.Base(file)))
	}

	// The wallpaper of the other mode, in a theme.toml theme.
	supports := filepath.Join(os.Getenv("PATH"), "omarchy-theme-unpack")
	writeExecutable(t, supports, "#!/bin/bash\necho '{}'\n")
	stubUnpackCheck(t, nil)
	state := NewThemeState()
	state.WallpaperPath = good
	light := customAppPaletteQ
	state.OtherMode = &ModeState{LightMode: true, Palette: light[:], WallpaperPath: disguised}
	target := filepath.Join(omarchy.UserThemesDir(), "two")
	err := writer.GenerateOmarchyV4Only(state, Settings{}, target)
	if err == nil || !strings.Contains(err.Error(), "not an image or a video") {
		t.Errorf("other mode: export = %v", err)
	}
	assertGone(t, target)
}
