package main

import (
	"path/filepath"
	"testing"

	"aether/internal/blueprint"
	"aether/internal/platform"
)

func blueprintApp(t *testing.T, names map[string]string) *App {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	app := &App{blueprints: blueprint.NewService()}
	colors := make([]string, 16)
	for i := range colors {
		colors[i] = "#123456"
	}
	for filename, name := range names {
		bp := blueprint.Blueprint{Name: name, Palette: blueprint.PaletteData{Colors: colors}}
		if err := platform.WriteJSON(filepath.Join(platform.BlueprintDir(), filename), bp); err != nil {
			t.Fatal(err)
		}
	}
	return app
}

func TestBlueprintExistsMatchesTheSave(t *testing.T) {
	app := blueprintApp(t, map[string]string{"Ocean-2.json": "Ocean 2"})
	if app.BlueprintExists("Oce") {
		t.Error("a part of a filename counts as a match")
	}
	if !app.BlueprintExists("ocean 2") {
		t.Error("the full name does not match")
	}
}

func TestDeleteBlueprintRemovesTheSelectedFile(t *testing.T) {
	app := blueprintApp(t, map[string]string{"a.json": "Sky", "b.json": "Sky"})
	if err := app.DeleteBlueprint("b.json"); err != nil {
		t.Fatal(err)
	}
	if platform.FileExists(filepath.Join(platform.BlueprintDir(), "b.json")) ||
		!platform.FileExists(filepath.Join(platform.BlueprintDir(), "a.json")) {
		t.Error("the wrong file is deleted")
	}
}
