package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"time"
)

var displayQueryTimeout = 1500 * time.Millisecond

func runDisplayQuery(ctx context.Context, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.WaitDelay = 100 * time.Millisecond
	return cmd.Output()
}

// NativeMonitorResolution returns the unscaled physical pixel dimensions of the
// focused enabled display. Returns (0, 0) if detection is unavailable.
func NativeMonitorResolution() (int, int) {
	ctx, cancel := context.WithTimeout(context.Background(), displayQueryTimeout)
	defer cancel()

	if os.Getenv("HYPRLAND_INSTANCE_SIGNATURE") == "" {
		return 0, 0
	}
	out, err := runDisplayQuery(ctx, "hyprctl", "monitors", "-j")
	if err != nil {
		return 0, 0
	}
	return parseHyprlandMonitors(out)
}

// NativeMonitorResolutionString returns the native display resolution formatted
// as "WxH" (e.g. "3440x1440"), or "" if detection is unavailable.
func NativeMonitorResolutionString() string {
	w, h := NativeMonitorResolution()
	if w <= 0 || h <= 0 {
		return ""
	}
	return fmt.Sprintf("%dx%d", w, h)
}

func parseHyprlandMonitors(data []byte) (int, int) {
	var monitors []struct {
		Width     int  `json:"width"`
		Height    int  `json:"height"`
		Transform int  `json:"transform"`
		Focused   bool `json:"focused"`
		Disabled  bool `json:"disabled"`
	}
	if json.Unmarshal(data, &monitors) != nil {
		return 0, 0
	}
	chosen := -1
	for i, mon := range monitors {
		if mon.Disabled || mon.Width <= 0 || mon.Height <= 0 {
			continue
		}
		if chosen == -1 || mon.Focused {
			chosen = i
		}
		if mon.Focused {
			break
		}
	}
	if chosen == -1 {
		return 0, 0
	}
	m := monitors[chosen]
	if m.Transform%2 != 0 {
		return m.Height, m.Width
	}
	return m.Width, m.Height
}
