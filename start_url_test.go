package main

import "testing"

// The origin must stay the one of Aether 5.1, or users lose their localStorage.
func TestStartURLKeepsTheStorageOrigin(t *testing.T) {
	t.Setenv("FRONTEND_DEVSERVER_URL", "")
	if got := startURL(); got != "wails://wails/" {
		t.Errorf("startURL() = %q, want wails://wails/", got)
	}
	t.Setenv("FRONTEND_DEVSERVER_URL", "http://localhost:9245")
	if got := startURL(); got != "" {
		t.Errorf("startURL() with a dev server = %q, want the Wails default", got)
	}
}
