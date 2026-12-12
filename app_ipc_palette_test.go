package main

import (
	"path/filepath"
	"testing"

	"aether/internal/color"
	"aether/internal/theme"
	"aether/ipc"
)

func TestRemoteExtractionStartsWithFreshRoles(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	path := filepath.Join(t.TempDir(), "source.png")
	writeTwoColorPNG(t, path)
	a := &App{state: theme.NewThemeState()}
	a.state.ExtendedColors = map[string]string{"accent": "#fefefe", "brown": "#112233"}
	a.state.Adjustments.Brightness = 20
	result := a.HandleIPC(ipc.Request{Cmd: "extract", Path: path})
	if !result.OK || result.Mode != "normal" {
		t.Fatalf("first extraction: %+v", result)
	}
	vars := a.ComputeVariables(result.Palette, a.state.ExtendedColors, false)
	if vars["accent"] != result.Palette[4] || vars["cursor"] != result.Palette[7] || vars["brown"] == "#112233" {
		t.Fatalf("extraction kept previous roles: %v", vars)
	}
	if a.state.Adjustments != color.DefaultAdjustments() {
		t.Fatal("extraction kept previous adjustments")
	}
}

func TestRemotePaletteEditsAreAtomic(t *testing.T) {
	a := &App{state: theme.NewThemeState()}
	bad := theme.DefaultPalette
	bad[15] = "#ZZ0000"
	for _, req := range []ipc.Request{
		{Cmd: "set-color", Index: 2, Value: "#invalid"},
		{Cmd: "set-palette", Palette: bad[:]},
		{Cmd: "set-palette", Palette: append(theme.DefaultPalette[:], "#123456")},
	} {
		if a.HandleIPC(req).OK || a.state.Palette != theme.DefaultPalette || a.state.BasePalette != theme.DefaultPalette {
			t.Fatalf("invalid edit changed the palette: %+v", req)
		}
	}
	a.state.ExtendedColors = map[string]string{"selection_foreground": theme.DefaultPalette[0], "selection_background": theme.DefaultPalette[7]}
	a.HandleIPC(ipc.Request{Cmd: "set-color", Index: 0, Value: "#102030"})
	a.HandleIPC(ipc.Request{Cmd: "adjust"})
	if a.state.Palette[0] != "#102030" || a.state.ExtendedColors["selection_foreground"] != "#102030" {
		t.Fatalf("adjustment lost the manual background: %+v", a.state.Snapshot())
	}
}
