package main

import (
	"context"
	"os"
	"testing"

	"aether/internal/omarchy"
)

// A blocked App writes no file, opens no socket and starts no watcher.
func TestStartupBlockedCreatesNothing(t *testing.T) {
	states := []omarchy.SupportState{
		omarchy.SupportOld,
		omarchy.SupportUnreadable,
		omarchy.SupportNotFound,
		omarchy.SupportUnverified,
	}
	for _, state := range states {
		t.Run(string(state), func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("XDG_CONFIG_HOME", home+"/.config")
			t.Setenv("XDG_DATA_HOME", home+"/.local/share")
			t.Setenv("XDG_CACHE_HOME", home+"/.cache")
			t.Setenv("XDG_STATE_HOME", home+"/.local/state")
			t.Setenv("XDG_RUNTIME_DIR", home+"/run")

			// main.go builds a blocked App this way.
			app := newBlockedApp(omarchy.Support{
				State:  state,
				Output: "4.0.6-1",
				Lines:  omarchy.SupportMessage(state, "4.0.6-1"),
			})
			defer app.CloseIPC()

			ctx := context.Background()
			app.startup(ctx)

			if app.ipcServer != nil {
				t.Fatal("ipcServer is set on a blocked start")
			}
			if app.ctx != ctx {
				t.Fatal("ctx is not set")
			}
			entries, err := os.ReadDir(home)
			if err != nil {
				t.Fatal(err)
			}
			for _, e := range entries {
				t.Errorf("blocked start created %s under HOME", e.Name())
			}
			if got := app.GetSupportStatus(); got.State != state {
				t.Fatalf("GetSupportStatus state = %q, want %q", got.State, state)
			}
		})
	}
}
