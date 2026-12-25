package update

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestManagedUpgradeGuards(t *testing.T) {
	previousCommand := packageUpdateCommand
	packageUpdateCommand = "omarchy-update"
	t.Cleanup(func() { packageUpdateCommand = previousCommand })
	t.Setenv("PATH", t.TempDir())
	for _, available := range []bool{false, true} {
		var stdout, stderr bytes.Buffer
		err := Upgrade(context.Background(), Release{CurrentVersion: "4.30.0", UpdateAvailable: available}, &stdout, &stderr)
		if err == nil || !strings.Contains(err.Error(), "run: omarchy-update") {
			t.Errorf("Upgrade(available=%t) error = %v", available, err)
		}
		if stdout.Len() != 0 || stderr.Len() != 0 {
			t.Errorf("Upgrade(available=%t) wrote output", available)
		}
	}
	if err := OpenUpgradeTerminal("/missing/aether"); err == nil || !strings.Contains(err.Error(), "run: omarchy-update") {
		t.Errorf("OpenUpgradeTerminal error = %v", err)
	}
}

func TestOpenUpgradeTerminalUsesTheDefaultTerminal(t *testing.T) {
	// A package build sets the command, and then no terminal opens.
	previousCommand := packageUpdateCommand
	packageUpdateCommand = ""
	t.Cleanup(func() { packageUpdateCommand = previousCommand })
	dir := t.TempDir()
	argsPath := filepath.Join(dir, "args")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > \"" + argsPath + ".tmp\"\n/usr/bin/mv \"" + argsPath + ".tmp\" \"" + argsPath + "\"\n"
	if err := os.WriteFile(filepath.Join(dir, "xdg-terminal-exec"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)

	if err := OpenUpgradeTerminal("/opt/my apps/aether"); err != nil {
		t.Fatal(err)
	}
	var args []byte
	var err error
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		if args, err = os.ReadFile(argsPath); err == nil {
			break
		}
	}
	if got, want := string(args), "-e\n/opt/my apps/aether\nupgrade\n"; got != want {
		t.Errorf("xdg-terminal-exec arguments = %q, %v; want %q", got, err, want)
	}
}

func TestRegisterURLHandler(t *testing.T) {
	dir := t.TempDir()
	argsPath := filepath.Join(dir, "args")
	commandPath := filepath.Join(dir, "xdg-mime")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > \"" + argsPath + "\"\n"
	if err := os.WriteFile(commandPath, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	t.Setenv("XDG_DATA_HOME", filepath.Join(dir, "data"))

	var stdout, stderr bytes.Buffer
	if err := registerURLHandler(context.Background(), &stdout, &stderr); err != nil {
		t.Fatal(err)
	}

	args, err := os.ReadFile(argsPath)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(args), "default\nli.oever.aether.url-handler.desktop\nx-scheme-handler/aether\n"; got != want {
		t.Errorf("xdg-mime arguments = %q; want %q", got, want)
	}
	if got, want := stdout.String(), "Registered aether:// as the default protocol handler.\n"; got != want {
		t.Errorf("stdout = %q; want %q", got, want)
	}
}

func TestInstallLinuxBinaryNeedsTheArchiveAndNeverCallsDpkg(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "dpkg-called")
	script := "#!/bin/sh\ntouch \"" + marker + "\"\n"
	for _, name := range []string{"dpkg-query", "dpkg", "sudo"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir)

	var stdout, stderr bytes.Buffer
	err := installLinuxBinary(context.Background(), Release{LatestVersion: "9.9.9"}, &stdout, &stderr)
	if err == nil || !strings.Contains(err.Error(), "does not include aether-linux-") {
		t.Errorf("installLinuxBinary error = %v; want a missing archive error", err)
	}
	if _, statErr := os.Stat(marker); statErr == nil {
		t.Error("installLinuxBinary ran a dpkg or sudo command")
	}
}
