package omarchy

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

// resetSupport clears the cached result so that a test can run the check again.
func resetSupport(t *testing.T) {
	t.Helper()
	supportOnce = sync.Once{}
	supportResult = Support{}
	t.Cleanup(func() {
		supportOnce = sync.Once{}
		supportResult = Support{}
	})
}

// fakeOmarchy puts an omarchy script on a PATH that holds nothing else. The
// script appends its arguments to the returned log, then runs body.
func fakeOmarchy(t *testing.T, body string) (logPath string) {
	t.Helper()
	bin := t.TempDir()
	logPath = filepath.Join(t.TempDir(), "log")
	script := "#!/bin/sh\necho \"$*\" >> '" + logPath + "'\n" + body + "\n"
	if err := os.WriteFile(filepath.Join(bin, "omarchy"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":/usr/bin:/bin")
	t.Setenv("OMARCHY_PATH", "")
	resetSupport(t)
	return logPath
}

var versionTable = []struct {
	output string
	want   SupportState
}{
	{"4.5.0-2", SupportSupported},
	{"4.5.0", SupportSupported},
	{"4.5.3-1", SupportSupported},
	{"4.10.0-1", SupportSupported},
	{"5.0.0-1", SupportSupported},
	{"4.4.9-1", SupportOld},
	{"4.0.6-1", SupportOld},
	{"4.6.0rc1-1", SupportSupported},
	{"4.6.0rc1", SupportSupported},
	{"5.0.0rc2-1", SupportSupported},
	{"4.5.0rc1-1", SupportOld},
	{"4.5.0rc3-1", SupportOld},
	{"4.5.1rc1-1", SupportSupported},
	{"4.0.0.r7474.g1a2b3c4-1", SupportSupported},
	{"4.0.0.r8379.gf989b43-1", SupportSupported},
	{"4.0.0.r8612.ge3c73b3-1", SupportSupported},
	{"4.0.0.r10000.g1a2b3c4-1", SupportSupported},
	{"4.0.0.r7473.g1a2b3c4-1", SupportOld},
	{"4.0.0.r6072.g0c4a1b2-1", SupportOld},
	{"4.6.0.r7000.g1a2b3c4-1", SupportOld},
	{"dev (f989b43)", SupportUnverified},
	{"dev (37c13fc9b1)", SupportUnverified},
	{"dev", SupportUnverified},
	{"dev ()", SupportUnreadable},
	{"dev (xyz)", SupportUnreadable},
	{"developer", SupportUnreadable},
	{"", SupportUnreadable},
	{"4.5", SupportUnreadable},
	{"Omarchy 4.5.0", SupportUnreadable},
	{"4.5.0-2\nextra", SupportUnreadable},
	{" 4.5.0-2 \n", SupportSupported},
	{"4.5.0-2.1", SupportSupported},
	{"4.5.0-", SupportUnreadable},
	{"4.5.0rc-1", SupportUnreadable},
	{"99999999999999999999.5.0", SupportUnreadable},
}

func TestClassifyVersion(t *testing.T) {
	for _, tt := range versionTable {
		if got := ClassifyVersion(tt.output); got != tt.want {
			t.Errorf("ClassifyVersion(%q) = %q, want %q", tt.output, got, tt.want)
		}
	}
}

func TestCheckSupportWithFakeOmarchy(t *testing.T) {
	for _, tt := range versionTable {
		t.Run(tt.output, func(t *testing.T) {
			data := filepath.Join(t.TempDir(), "out")
			if err := os.WriteFile(data, []byte(tt.output), 0o644); err != nil {
				t.Fatal(err)
			}
			fakeOmarchy(t, "cat '"+data+"'")
			if got := CheckSupport().State; got != tt.want {
				t.Errorf("CheckSupport().State = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCheckSupportNotFound(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	resetSupport(t)
	got := CheckSupport()
	if got.State != SupportNotFound {
		t.Fatalf("state = %q, want not-found", got.State)
	}
	if len(got.Lines) != 3 || got.Lines[1] != "Aether cannot find Omarchy on this system." {
		t.Errorf("lines = %q", got.Lines)
	}
}

func TestCheckSupportExitCodeOneIsUnreadable(t *testing.T) {
	fakeOmarchy(t, "echo 4.5.0-2\nexit 1")
	got := CheckSupport()
	if got.State != SupportUnreadable {
		t.Errorf("state = %q, want unreadable", got.State)
	}
	if got.Output != "" {
		t.Errorf("output = %q, want empty", got.Output)
	}
}

func TestCheckSupportUnreadableTextLeavesOutputEmpty(t *testing.T) {
	fakeOmarchy(t, "echo 'Omarchy 4.5.0'")
	got := CheckSupport()
	if got.State != SupportUnreadable {
		t.Errorf("state = %q, want unreadable", got.State)
	}
	if got.Output != "" {
		t.Errorf("output = %q, want empty", got.Output)
	}
}

func isolatedGitEnv() []string {
	env := make([]string, 0, len(os.Environ())+4)
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		switch key {
		case "GIT_CONFIG", "GIT_CONFIG_GLOBAL", "GIT_CONFIG_SYSTEM",
			"GIT_CONFIG_NOSYSTEM", "GIT_CONFIG_PARAMETERS", "GIT_CONFIG_COUNT",
			"GIT_DIR", "GIT_WORK_TREE":
			continue
		}
		env = append(env, entry)
	}
	return append(env,
		"GIT_CONFIG_GLOBAL=/dev/null",
		"GIT_CONFIG_SYSTEM=/dev/null",
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_TERMINAL_PROMPT=0",
	)
}

func runGitCmd(t *testing.T, args ...string) {
	t.Helper()
	cmdArgs := append([]string{
		"-c", "commit.gpgsign=false",
		"-c", "tag.gpgsign=false",
		"-c", "core.hooksPath=/dev/null",
		"-c", "init.defaultBranch=main",
	}, args...)
	cmd := exec.Command("git", cmdArgs...)
	cmd.Env = isolatedGitEnv()
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, out)
	}
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	runGitCmd(t, append([]string{"-C", dir}, args...)...)
}

func initGitRepo(t *testing.T, tags ...string) string {
	t.Helper()
	dir := t.TempDir()
	runGit(t, dir, "init")
	runGit(t, dir, "config", "user.name", "Test")
	runGit(t, dir, "config", "user.email", "test@example.com")
	if err := os.WriteFile(filepath.Join(dir, "README"), []byte("omarchy\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", "README")
	runGit(t, dir, "commit", "-m", "initial")
	for _, tag := range tags {
		runGit(t, dir, "tag", tag)
	}
	return dir
}

func TestCheckSupportLinkedCheckout(t *testing.T) {
	t.Run("supported release tag", func(t *testing.T) {
		checkout := initGitRepo(t, "v4.5.0")
		fakeOmarchy(t, "echo 'dev (37c13fc9b1)'")
		t.Setenv("OMARCHY_PATH", checkout+"/")
		got := CheckSupport()
		if got.State != SupportSupported {
			t.Fatalf("state = %q, want supported (lines=%q)", got.State, got.Lines)
		}
		if got.Output != "dev (37c13fc9b1)" {
			t.Errorf("output = %q, want dev (37c13fc9b1)", got.Output)
		}
	})

	t.Run("supported rc tag with bare dev output", func(t *testing.T) {
		checkout := initGitRepo(t, "v4.6.0-rc1")
		fakeOmarchy(t, "echo 'dev'")
		t.Setenv("OMARCHY_PATH", checkout)
		got := CheckSupport()
		if got.State != SupportSupported {
			t.Fatalf("state = %q, want supported", got.State)
		}
		if got.Output != "dev" {
			t.Errorf("output = %q, want dev", got.Output)
		}
	})

	t.Run("old checkout tag", func(t *testing.T) {
		for _, tag := range []string{"v4.0.6", "v4.5.0-rc1"} {
			t.Run(tag, func(t *testing.T) {
				checkout := initGitRepo(t, tag)
				fakeOmarchy(t, "echo 'dev (0c4a1b2)'")
				t.Setenv("OMARCHY_PATH", checkout)
				got := CheckSupport()
				if got.State != SupportOld {
					t.Fatalf("state = %q, want old", got.State)
				}
				if got.Output != "dev (0c4a1b2)" {
					t.Errorf("output = %q, want dev (0c4a1b2)", got.Output)
				}
			})
		}
	})

	t.Run("shallow clone without supported tag is unverified", func(t *testing.T) {
		origin := initGitRepo(t, "v4.0.6")
		if err := os.WriteFile(filepath.Join(origin, "README"), []byte("newer\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		runGit(t, origin, "commit", "-am", "second")

		shallow := filepath.Join(t.TempDir(), "shallow")
		runGitCmd(t, "clone", "--depth=1", "file://"+origin, shallow)

		fakeOmarchy(t, "echo 'dev (abc1234)'")
		t.Setenv("OMARCHY_PATH", shallow)
		got := CheckSupport()
		if got.State != SupportUnverified {
			t.Fatalf("state = %q, want unverified", got.State)
		}
	})

	t.Run("shallow clone with supported tag on HEAD passes", func(t *testing.T) {
		origin := initGitRepo(t, "v4.6.0")
		shallow := filepath.Join(t.TempDir(), "shallow")
		runGitCmd(t, "clone", "--depth=1", "--branch", "v4.6.0", "file://"+origin, shallow)

		fakeOmarchy(t, "echo 'dev (abc1234)'")
		t.Setenv("OMARCHY_PATH", shallow)
		got := CheckSupport()
		if got.State != SupportSupported {
			t.Fatalf("state = %q, want supported", got.State)
		}
	})

	t.Run("non-shallow commit count at or above minimum passes", func(t *testing.T) {
		checkout := t.TempDir()
		bin := t.TempDir()
		omarchyScript := "#!/bin/sh\necho 'dev (37c13fc9b1)'\n"
		if err := os.WriteFile(filepath.Join(bin, "omarchy"), []byte(omarchyScript), 0o755); err != nil {
			t.Fatal(err)
		}
		gitScript := `#!/bin/sh
case "$*" in
  *"--is-inside-work-tree"*) echo "true" ;;
  *"tag --merged"*) echo "v4.5.0-rc1" ;;
  *"--is-shallow-repository"*) echo "false" ;;
  *"rev-list --count"*) echo "7474" ;;
  *) exit 1 ;;
esac
`
		if err := os.WriteFile(filepath.Join(bin, "git"), []byte(gitScript), 0o755); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", bin)
		t.Setenv("OMARCHY_PATH", checkout)
		resetSupport(t)

		got := CheckSupport()
		if got.State != SupportSupported {
			t.Fatalf("state = %q, want supported", got.State)
		}
	})

	t.Run("non-git OMARCHY_PATH is unverified without update hint", func(t *testing.T) {
		checkout := t.TempDir()
		fakeOmarchy(t, "echo 'dev'")
		t.Setenv("OMARCHY_PATH", checkout)
		got := CheckSupport()
		if got.State != SupportUnverified {
			t.Fatalf("state = %q, want unverified", got.State)
		}
		if len(got.Lines) != 3 {
			t.Fatalf("lines = %q, want 3 lines", got.Lines)
		}
		if strings.Contains(strings.Join(got.Lines, "\n"), "omarchy-update") {
			t.Errorf("unverified lines unexpectedly recommend omarchy-update: %q", got.Lines)
		}
	})

	t.Run("git fixtures ignore local signing and hooks config", func(t *testing.T) {
		hooksDir := t.TempDir()
		if err := os.WriteFile(filepath.Join(hooksDir, "pre-commit"), []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		globalCfg := filepath.Join(t.TempDir(), "gitconfig")
		cfgBody := "[commit]\n\tgpgsign = true\n[tag]\n\tgpgsign = true\n[gpg]\n\tprogram = /nonexistent-gpg\n[core]\n\thooksPath = " + hooksDir + "\n"
		if err := os.WriteFile(globalCfg, []byte(cfgBody), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Setenv("GIT_CONFIG_GLOBAL", globalCfg)

		checkout := initGitRepo(t, "v4.5.0")
		fakeOmarchy(t, "echo 'dev (37c13fc9b1)'")
		t.Setenv("OMARCHY_PATH", checkout)
		if got := CheckSupport(); got.State != SupportSupported {
			t.Fatalf("state = %q, want supported", got.State)
		}
	})
}

func TestCheckSupportIgnoresStderr(t *testing.T) {
	fakeOmarchy(t, "echo warning >&2\necho 4.5.0-2")
	if got := CheckSupport(); got.State != SupportSupported || got.Output != "4.5.0-2" {
		t.Errorf("CheckSupport() = %+v", got)
	}
}

func TestCheckSupportTimeout(t *testing.T) {
	fakeOmarchy(t, "sleep 10")
	start := time.Now()
	got := CheckSupport()
	if elapsed := time.Since(start); elapsed > 6*time.Second {
		t.Errorf("CheckSupport() took %s, want 6s or less", elapsed)
	}
	if got.State != SupportUnreadable {
		t.Errorf("state = %q, want unreadable", got.State)
	}
}

func TestCheckSupportOutputLimit(t *testing.T) {
	fakeOmarchy(t, "head -c 100000 /dev/zero | tr '\\0' 4")
	if got := CheckSupport().State; got != SupportUnreadable {
		t.Errorf("state = %q, want unreadable", got)
	}
}

func TestCheckSupportRunsVersionOnce(t *testing.T) {
	logPath := fakeOmarchy(t, "echo 4.5.0-2")
	for i := 0; i < 4; i++ {
		CheckSupport()
	}
	caps := DetectCapabilities()
	data, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Split(strings.TrimSpace(string(data)), "\n"); !reflect.DeepEqual(got, []string{"version"}) {
		t.Errorf("log = %q, want one line version", got)
	}
	if caps.Version != "4.5.0-2" {
		t.Errorf("DetectCapabilities().Version = %q, want 4.5.0-2", caps.Version)
	}
}

func TestSupportMessage(t *testing.T) {
	old := SupportMessage(SupportOld, " 4.0.6-1\n")
	want := []string{
		"Aether needs Omarchy 4.5 or later",
		"This system has Omarchy 4.0.6-1.",
		"To update Omarchy, run omarchy-update in a terminal. Then start Aether again.",
	}
	if !reflect.DeepEqual(old, want) {
		t.Errorf("old = %q", old)
	}
	if SupportMessage(SupportSupported, "4.5.0-2") != nil {
		t.Error("supported state has a message")
	}
	if !(Support{State: SupportSupported}).Supported() || (Support{State: SupportOld}).Supported() {
		t.Error("Supported() is wrong")
	}
	unverified := SupportMessage(SupportUnverified, "dev (37c13fc9b1)")
	wantUnverified := []string{
		"Aether needs Omarchy 4.5 or later",
		"Aether cannot verify compatibility for the linked Omarchy checkout.",
		"Make sure the linked Omarchy checkout is a 4.5 or later git checkout, or unlink it. Then start Aether again.",
	}
	if !reflect.DeepEqual(unverified, wantUnverified) {
		t.Errorf("unverified = %q, want %q", unverified, wantUnverified)
	}
}
