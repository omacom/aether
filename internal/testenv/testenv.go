// Package testenv keeps the tests away from the files of the developer. Only
// tests import it.
package testenv

import (
	"os"
	"path/filepath"
	"testing"
)

// isolated marks a test process that a test started. It keeps the folders of
// that test.
const isolated = "AETHER_TEST_ISOLATED"

// Run runs the tests with a temporary home and returns the exit code. Each XDG
// folder is unset, so it is below the home that a test sets.
func Run(m *testing.M) int {
	if os.Getenv(isolated) != "" {
		return m.Run()
	}
	home, err := os.MkdirTemp("", "aether-test-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(home)
	for _, name := range []string{"XDG_CONFIG_HOME", "XDG_CACHE_HOME", "XDG_DATA_HOME", "XDG_STATE_HOME"} {
		os.Unsetenv(name)
	}
	os.Setenv("XDG_RUNTIME_DIR", filepath.Join(home, "run"))
	os.Setenv("HOME", home)
	os.Setenv(isolated, "1")
	return m.Run()
}
