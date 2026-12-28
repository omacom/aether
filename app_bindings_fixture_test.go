package main

// The frontend tests run against what Go really sends, and Go decodes what the
// frontend really sends. Both sides keep their JSON in frontend/tests/fixtures.

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aether/internal/events"
	"aether/internal/omarchy"
	"aether/internal/theme"
	"aether/ipc"
)

// UPDATE_FIXTURES=1 go test -run TestBindingFixtures . writes the file again.
func TestBindingFixtures(t *testing.T) {
	home := themeTomlEnv(t, false)
	installTheme(t, "hand", twoModeToml)
	app := NewApp()
	values := map[string]any{}

	doc, err := app.LoadThemeForEditing("hand")
	if err != nil {
		t.Fatal(err)
	}
	values["document"] = doc

	request := editor(t, app, "hand")
	request["name"] = "mine"
	request["appOverrides"] = map[string]any{"kitty": map[string]any{"background": "#000000"}}
	plan, err := app.PlanThemeOutput(jsonAs[PlanThemeOutputRequest](t, request))
	if err != nil {
		t.Fatal(err)
	}
	values["plan"] = plan
	added, err := app.AddPalette(jsonAs[ApplyThemeRequest](t, request))
	if err != nil {
		t.Fatal(err)
	}
	values["addedPalette"] = added

	request["appOverrides"] = map[string]any{}
	values["saveResult"] = saveAs(t, app, request, "mine")

	// Blueprints: a theme.toml one with a bad value, a plain one that lost its
	// wallpaper.
	request = editor(t, app, "hand")
	request["name"] = "Themed"
	request["adjustments"] = map[string]any{"vibrance": 5}
	request["otherMode"].(map[string]any)["adjustments"] = map[string]any{"contrast": 3}
	request["look"].(map[string]any)["both"].(map[string]any)["hyprland.gaps_in"] = map[string]any{"value": 999, "state": "ok"}
	if err := app.SaveBlueprint(jsonAs[SaveBlueprintRequest](t, request)); err != nil {
		t.Fatal(err)
	}
	colors := make([]string, 16)
	for i := range colors {
		colors[i] = "#101010"
	}
	if err := app.SaveBlueprint(SaveBlueprintRequest{Name: "Plain", Palette: colors, WallpaperPath: filepath.Join(home, "gone.png")}); err != nil {
		t.Fatal(err)
	}
	listed, err := app.ListBlueprints()
	if err != nil {
		t.Fatal(err)
	}
	byName := map[string]any{}
	for _, entry := range listed {
		entry["timestamp"] = 1
		byName[entry["name"].(string)] = entry
	}
	values["blueprints"] = byName

	var event any
	events.SetEmitter(func(name string, data any) {
		if name == "ipc-state-changed" {
			event = data
		}
	})
	t.Cleanup(func() { events.SetEmitter(nil) })
	app.ctx = context.Background()
	response := app.HandleIPC(ipc.Request{Cmd: "load-blueprint", Name: "Themed"})
	if !response.OK {
		t.Fatal(response.Error)
	}
	values["loadEvent"] = event
	values["initialState"] = app.GetInitialState()

	themed, err := app.blueprints.FindByName("Themed")
	if err != nil {
		t.Fatal(err)
	}
	imported, err := app.importFile(themed.Path, "blueprint")
	if err != nil {
		t.Fatal(err)
	}
	imported.Path = "imported.json"
	values["importResult"] = imported

	values["recoveryFull"] = json.RawMessage(marshalBindingError(&theme.RecoveryFullError{Path: filepath.Join(home, "recovery")}))
	values["unsafeEdit"] = json.RawMessage(marshalBindingError(&omarchy.ThemeFileError{
		Code: omarchy.ErrUnsafeEdit, Section: "light.colors", Key: "accent", Line: 12,
	}))

	data, err := json.MarshalIndent(values, "", "    ")
	if err != nil {
		t.Fatal(err)
	}
	// The temporary folder differs from run to run.
	got := strings.ReplaceAll(string(data), home, "/home/u") + "\n"
	fixture := filepath.Join("frontend", "tests", "fixtures", "go-bindings.json")
	if os.Getenv("UPDATE_FIXTURES") != "" {
		if err := os.WriteFile(fixture, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(fixture)
	if err != nil || string(want) != got {
		t.Errorf("%s is not what Go sends now (%v). Run: UPDATE_FIXTURES=1 go test -run TestBindingFixtures .", fixture, err)
	}
}

// Every field the frontend sends has a place in the request that receives it.
func TestFrontendRequestsDecode(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("frontend", "tests", "fixtures", "frontend-requests.json"))
	if err != nil {
		t.Fatal(err)
	}
	var requests map[string]json.RawMessage
	if err := json.Unmarshal(data, &requests); err != nil {
		t.Fatal(err)
	}
	targets := map[string]any{
		"apply":     &ApplyThemeRequest{},
		"save":      &SaveAndApplyThemeRequest{},
		"plan":      &PlanThemeOutputRequest{},
		"export":    &ExportThemeRequest{},
		"blueprint": &SaveBlueprintRequest{},
		"sync":      &SyncStateRequest{},
	}
	if len(requests) != len(targets) {
		t.Fatalf("requests: %d, want %d", len(requests), len(targets))
	}
	for name, target := range targets {
		var request map[string]any
		if err := json.Unmarshal(requests[name], &request); err != nil {
			t.Fatal(err)
		}
		// The frontend sends all its settings, also the one only it reads.
		if settings, ok := request["settings"].(map[string]any); ok {
			delete(settings, "wallpaperFolder")
		}
		body, err := json.Marshal(request)
		if err != nil {
			t.Fatal(err)
		}
		decoder := json.NewDecoder(bytes.NewReader(body))
		// The sync and export requests take the editor's snapshot, which has a
		// few fields they ignore.
		if name != "sync" {
			decoder.DisallowUnknownFields()
		}
		if err := decoder.Decode(target); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	save := targets["save"].(*SaveAndApplyThemeRequest)
	if save.Source == nil || save.Source.Toml == "" || save.OtherMode == nil || len(save.OtherMode.Palette) != 16 ||
		save.OtherMode.Adjustments["contrast"] != 3 || save.Look == nil || len(save.Look.Both) == 0 {
		t.Errorf("save request: %+v", save.ThemeFileFields)
	}
}
