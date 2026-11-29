package platform

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"
)

// RunSync executes a command synchronously and returns its combined stdout.
// LD_PRELOAD is stripped from the environment to prevent layer-shell conflicts.
func RunSync(name string, args ...string) (string, error) {
	return RunSyncEnv(nil, name, args...)
}

// RunSyncEnv executes a command with additional environment values and returns
// its combined output. Values in extraEnv replace inherited values.
func RunSyncEnv(extraEnv map[string]string, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Env = mergeEnv(filteredEnv(), extraEnv)

	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output

	if err := cmd.Run(); err != nil {
		message := strings.TrimSpace(output.String())
		if message != "" {
			return output.String(), fmt.Errorf("%s: %w", message, err)
		}
		return output.String(), err
	}
	return output.String(), nil
}

// ErrOutputTooLarge reports that a command wrote more than the allowed output.
var ErrOutputTooLarge = errors.New("command output exceeds the limit")

// limitedWriter keeps at most max bytes and fails on the first byte past it.
type limitedWriter struct {
	buf      bytes.Buffer
	max      int
	overflow bool
}

func (w *limitedWriter) Write(p []byte) (int, error) {
	if w.buf.Len()+len(p) > w.max {
		w.overflow = true
		return 0, ErrOutputTooLarge
	}
	return w.buf.Write(p)
}

// RunStdout runs a command and returns its stdout only. It stops the command
// and its child processes after timeout, and fails when stdout is larger than
// maxBytes. Stdin is /dev/null and stderr is discarded.
// LD_PRELOAD is stripped from the environment.
func RunStdout(timeout time.Duration, maxBytes int, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Env = filteredEnv()
	cmd.Stdin = nil
	cmd.Stderr = nil
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
	cmd.WaitDelay = time.Second

	out := &limitedWriter{max: maxBytes}
	cmd.Stdout = out

	err := cmd.Run()
	if out.overflow {
		return "", ErrOutputTooLarge
	}
	if err == nil && ctx.Err() != nil {
		err = ctx.Err()
	}
	if err != nil {
		return "", err
	}
	return out.buf.String(), nil
}

// RunAsync starts a command detached in the background and returns immediately.
// LD_PRELOAD is stripped from the environment to prevent layer-shell conflicts.
func RunAsync(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Env = filteredEnv()

	// Detach: discard all stdio so the child doesn't hold our fds.
	cmd.Stdin = nil
	cmd.Stdout = nil
	cmd.Stderr = nil

	return cmd.Start()
}

// RunAsyncWithTimeout starts a command detached in the background, like
// RunAsync, and returns after the start. The command runs in its own process
// group. A background goroutine reaps the command and kills the whole group
// when it runs longer than timeout.
func RunAsyncWithTimeout(timeout time.Duration, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Env = filteredEnv()
	cmd.Stdin = nil
	cmd.Stdout = nil
	cmd.Stderr = nil
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

	if err := cmd.Start(); err != nil {
		return err
	}
	pid := cmd.Process.Pid
	done := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(done)
	}()
	go func() {
		timer := time.NewTimer(timeout)
		defer timer.Stop()
		select {
		case <-done:
		case <-timer.C:
			_ = syscall.Kill(-pid, syscall.SIGKILL)
		}
	}()
	return nil
}

// CommandExists reports whether name resolves to an executable in PATH.
func CommandExists(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

// IsNvidiaWayland returns true if running on Wayland with an NVIDIA GPU.
// Checks XDG_SESSION_TYPE and /proc/driver/nvidia/version.
func IsNvidiaWayland() bool {
	if os.Getenv("XDG_SESSION_TYPE") != "wayland" &&
		os.Getenv("WAYLAND_DISPLAY") == "" {
		return false
	}
	_, err := os.Stat("/proc/driver/nvidia/version")
	return err == nil
}

// SetupOverlayWindow makes the given window class a full-screen floating overlay.
// On Hyprland it injects session-scoped windowrules via hyprctl; on other WMs
// it is a no-op (the Wails AlwaysOnTop + Frameless flags handle it).
func SetupOverlayWindow(appClass string) {
	if os.Getenv("HYPRLAND_INSTANCE_SIGNATURE") == "" {
		return
	}
	w, h := hyprlandMonitorSize()
	match := "match:class " + appClass
	rules := []string{
		match + ", float true",
		match + ", pin true",
		match + ", animation false",
		match + ", border_size 0",
		fmt.Sprintf("%s, size %d %d", match, w, h),
		match + ", move 0 0",
	}
	batch := make([]string, len(rules))
	for i, rule := range rules {
		batch[i] = "keyword windowrule " + rule
	}
	exec.Command("hyprctl", "--batch", strings.Join(batch, " ; ")).Run()
}

// MonitorSize returns the effective (scaled) pixel dimensions of the focused
// monitor. On Hyprland it queries hyprctl; elsewhere it falls back to 1920x1080.
func MonitorSize() (int, int) {
	if os.Getenv("HYPRLAND_INSTANCE_SIGNATURE") == "" {
		return 1920, 1080
	}
	return hyprlandMonitorSize()
}

// hyprlandMonitorSize returns the effective (scaled) pixel dimensions of the
// focused monitor via hyprctl.
func hyprlandMonitorSize() (int, int) {
	out, err := exec.Command("hyprctl", "monitors", "-j").Output()
	if err != nil {
		return 1920, 1080
	}
	var monitors []struct {
		Width   int     `json:"width"`
		Height  int     `json:"height"`
		Scale   float64 `json:"scale"`
		Focused bool    `json:"focused"`
	}
	if json.Unmarshal(out, &monitors) != nil || len(monitors) == 0 {
		return 1920, 1080
	}
	// Prefer the focused monitor, fall back to first.
	m := monitors[0]
	for _, mon := range monitors {
		if mon.Focused {
			m = mon
			break
		}
	}
	s := m.Scale
	if s <= 0 {
		s = 1
	}
	return int(math.Round(float64(m.Width) / s)),
		int(math.Round(float64(m.Height) / s))
}

// filteredEnv returns a copy of the current environment with LD_PRELOAD removed.
func filteredEnv() []string {
	env := os.Environ()
	filtered := make([]string, 0, len(env))
	for _, v := range env {
		if strings.HasPrefix(v, "LD_PRELOAD=") {
			continue
		}
		filtered = append(filtered, v)
	}
	return filtered
}

func mergeEnv(env []string, extra map[string]string) []string {
	if len(extra) == 0 {
		return env
	}

	merged := make([]string, 0, len(env)+len(extra))
	for _, value := range env {
		key, _, _ := strings.Cut(value, "=")
		if _, replaced := extra[key]; !replaced {
			merged = append(merged, value)
		}
	}
	for key, value := range extra {
		merged = append(merged, key+"="+value)
	}
	return merged
}
