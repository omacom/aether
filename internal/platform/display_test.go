package platform

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestParseHyprlandMonitors(t *testing.T) {
	tests := []struct {
		name  string
		input string
		wantW int
		wantH int
	}{
		{
			name:  "ignores fractional scale and returns physical pixels",
			input: `[{"width":3440,"height":1440,"scale":1.25,"transform":0,"focused":true,"disabled":false}]`,
			wantW: 3440,
			wantH: 1440,
		},
		{
			name: "prefers focused enabled monitor",
			input: `[
				{"width":1920,"height":1080,"transform":0,"focused":false,"disabled":false},
				{"width":3440,"height":1440,"transform":0,"focused":true,"disabled":false}
			]`,
			wantW: 3440,
			wantH: 1440,
		},
		{
			name: "skips disabled monitors",
			input: `[
				{"width":3840,"height":2160,"transform":0,"focused":true,"disabled":true},
				{"width":2560,"height":1600,"transform":0,"focused":false,"disabled":false}
			]`,
			wantW: 2560,
			wantH: 1600,
		},
		{
			name:  "swaps dimensions for 90 and 270 degree rotations",
			input: `[{"width":2560,"height":1440,"transform":1,"focused":true,"disabled":false}]`,
			wantW: 1440,
			wantH: 2560,
		},
		{
			name:  "handles empty monitor list",
			input: `[]`,
			wantW: 0,
			wantH: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w, h := parseHyprlandMonitors([]byte(tc.input))
			if w != tc.wantW || h != tc.wantH {
				t.Fatalf("parseHyprlandMonitors = (%d, %d); want (%d, %d)", w, h, tc.wantW, tc.wantH)
			}
		})
	}
}

func TestNativeMonitorResolutionStringUsesHyprctl(t *testing.T) {
	dir := t.TempDir()
	script := "#!/bin/sh\nprintf '[{\"width\":3440,\"height\":1440,\"scale\":1.25,\"transform\":0,\"focused\":true,\"disabled\":false}]'\n"
	if err := os.WriteFile(filepath.Join(dir, "hyprctl"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	t.Setenv("HYPRLAND_INSTANCE_SIGNATURE", "test-instance")

	if got := NativeMonitorResolutionString(); got != "3440x1440" {
		t.Fatalf("NativeMonitorResolutionString() = %q; want %q", got, "3440x1440")
	}
}

func TestNativeMonitorResolutionStringTimesOutOnHungCommand(t *testing.T) {
	sleepPath, err := exec.LookPath("sleep")
	if err != nil {
		t.Skip("sleep binary not found")
	}

	prev := displayQueryTimeout
	displayQueryTimeout = 50 * time.Millisecond
	t.Cleanup(func() { displayQueryTimeout = prev })

	dir := t.TempDir()
	script := fmt.Sprintf("#!/bin/sh\nexec %s 5\n", sleepPath)
	if err := os.WriteFile(filepath.Join(dir, "hyprctl"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	t.Setenv("HYPRLAND_INSTANCE_SIGNATURE", "test-instance")

	start := time.Now()
	got := NativeMonitorResolutionString()
	elapsed := time.Since(start)

	if got != "" {
		t.Fatalf("NativeMonitorResolutionString() = %q; want empty on timeout", got)
	}
	if elapsed >= 2*time.Second {
		t.Fatalf("NativeMonitorResolutionString() took %v; want prompt timeout", elapsed)
	}
}
