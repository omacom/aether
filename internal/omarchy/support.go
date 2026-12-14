package omarchy

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"aether/internal/platform"
)

// SupportState is the result of the Omarchy version check.
type SupportState string

const (
	SupportSupported  SupportState = "supported"
	SupportOld        SupportState = "old"
	SupportNotFound   SupportState = "not-found"
	SupportUnreadable SupportState = "unreadable"
	SupportUnverified SupportState = "unverified"
)

// Support is the outcome of the version check. Lines holds the 3 lines of the
// blocking message. It is empty when the state is supported.
type Support struct {
	State  SupportState `json:"state"`
	Output string       `json:"output"`
	Lines  []string     `json:"lines"`
}

// Supported reports whether the system runs a supported Omarchy release.
func (s Support) Supported() bool {
	return s.State == SupportSupported
}

const (
	// devBuildMinimum is the commit count of the v4.5.0 tag. A dev build with
	// this count or more passes.
	devBuildMinimum = 7474

	versionTimeout  = 5 * time.Second
	versionMaxBytes = 4 * 1024
	gitTagMaxBytes  = 64 * 1024

	defaultOmarchyPath = "/usr/share/omarchy"
	pkgrel             = `(?:-\d+(?:\.\d+)?)?`
)

var (
	releasePattern   = regexp.MustCompile(`^(\d+)\.(\d+)\.(\d+)` + pkgrel + `$`)
	candidatePattern = regexp.MustCompile(`^(\d+)\.(\d+)\.(\d+)rc\d+` + pkgrel + `$`)
	devBuildPattern  = regexp.MustCompile(`^\d+\.\d+\.\d+\.r(\d+)\.g[0-9a-fA-F]+` + pkgrel + `$`)
	linkedDevPattern = regexp.MustCompile(`^dev(?:\s+\([0-9a-fA-F]+\))?$`)
	tagRCPattern     = regexp.MustCompile(`^(\d+\.\d+\.\d+)-rc(\d+)$`)
)

// compareVersion compares 2 numeric triples.
func compareVersion(a, b [3]int) int {
	for i := range a {
		if a[i] != b[i] {
			if a[i] < b[i] {
				return -1
			}
			return 1
		}
	}
	return 0
}

func parseTriple(m []string) ([3]int, bool) {
	var v [3]int
	for i := 0; i < 3; i++ {
		n, err := strconv.Atoi(m[i+1])
		if err != nil {
			return v, false
		}
		v[i] = n
	}
	return v, true
}

// ClassifyVersion classifies the output of `omarchy version`. It returns
// SupportSupported, SupportOld, SupportUnverified or SupportUnreadable.
func ClassifyVersion(output string) SupportState {
	output = strings.TrimSpace(output)
	minimum := [3]int{4, 5, 0}

	if m := releasePattern.FindStringSubmatch(output); m != nil {
		v, ok := parseTriple(m)
		if !ok {
			return SupportUnreadable
		}
		if compareVersion(v, minimum) >= 0 {
			return SupportSupported
		}
		return SupportOld
	}
	if m := candidatePattern.FindStringSubmatch(output); m != nil {
		v, ok := parseTriple(m)
		if !ok {
			return SupportUnreadable
		}
		if compareVersion(v, minimum) > 0 {
			return SupportSupported
		}
		return SupportOld
	}
	if m := devBuildPattern.FindStringSubmatch(output); m != nil {
		n, err := strconv.Atoi(m[1])
		if err != nil {
			return SupportUnreadable
		}
		if n >= devBuildMinimum {
			return SupportSupported
		}
		return SupportOld
	}
	if linkedDevPattern.MatchString(output) {
		return SupportUnverified
	}
	return SupportUnreadable
}

const (
	supportLine1       = "Aether needs Omarchy 4.5 or later"
	supportUpdateLine  = "To update Omarchy, run omarchy-update in a terminal. Then start Aether again."
	supportInstallLine = "Install Omarchy 4.5 or later. Then start Aether again."
	supportLinkedLine  = "Make sure the linked Omarchy checkout is a 4.5 or later git checkout, or unlink it. Then start Aether again."
)

// SupportMessage returns the 3 lines of the blocking message for a state. It
// returns nil for a supported system.
func SupportMessage(state SupportState, output string) []string {
	switch state {
	case SupportOld:
		return []string{
			supportLine1,
			"This system has Omarchy " + strings.TrimSpace(output) + ".",
			supportUpdateLine,
		}
	case SupportNotFound:
		return []string{
			supportLine1,
			"Aether cannot find Omarchy on this system.",
			supportInstallLine,
		}
	case SupportUnverified:
		return []string{
			supportLine1,
			"Aether cannot verify compatibility for the linked Omarchy checkout.",
			supportLinkedLine,
		}
	case SupportUnreadable:
		return []string{
			supportLine1,
			"Aether cannot read the Omarchy version.",
			supportUpdateLine,
		}
	}
	return nil
}

var (
	supportOnce   sync.Once
	supportResult Support
)

// CheckSupport runs `omarchy version` 1 time in the process and caches the
// result. It reads stdout only.
func CheckSupport() Support {
	supportOnce.Do(func() {
		supportResult = checkSupportNow()
	})
	return supportResult
}

func checkSupportNow() Support {
	if !platform.CommandExists("omarchy") {
		return buildSupport(SupportNotFound, "")
	}
	out, err := platform.RunStdout(versionTimeout, versionMaxBytes, "omarchy", "version")
	if err != nil {
		return buildSupport(SupportUnreadable, "")
	}
	output := strings.TrimSpace(out)
	state := ClassifyVersion(output)
	if state == SupportUnverified {
		state = classifyLinkedCheckout(linkedCheckoutPath())
	}
	if state == SupportUnreadable {
		output = ""
	}
	return buildSupport(state, output)
}

func linkedCheckoutPath() string {
	path := strings.TrimSpace(os.Getenv("OMARCHY_PATH"))
	if path == "" {
		return ""
	}
	path = filepath.Clean(path)
	if path == defaultOmarchyPath {
		return ""
	}
	return path
}

func classifyTag(tag string) SupportState {
	v := strings.TrimPrefix(strings.TrimSpace(tag), "v")
	v = tagRCPattern.ReplaceAllString(v, "${1}rc${2}")
	return ClassifyVersion(v)
}

// classifyLinkedCheckout verifies whether a linked Omarchy checkout at
// omarchyPath meets the 4.5 minimum using merged git tags or non-shallow
// commit history.
func classifyLinkedCheckout(omarchyPath string) SupportState {
	if omarchyPath == "" {
		return SupportUnverified
	}
	info, err := os.Stat(omarchyPath)
	if err != nil || !info.IsDir() {
		return SupportUnverified
	}
	inside, err := platform.RunStdout(versionTimeout, versionMaxBytes, "git", "-C", omarchyPath, "rev-parse", "--is-inside-work-tree")
	if err != nil || strings.TrimSpace(inside) != "true" {
		return SupportUnverified
	}

	hasOldTag := false
	if tagsOut, err := platform.RunStdout(versionTimeout, gitTagMaxBytes, "git", "-C", omarchyPath, "tag", "--merged", "HEAD", "--list", "v[0-9]*", "[0-9]*"); err == nil {
		for _, line := range strings.Split(tagsOut, "\n") {
			tag := strings.TrimSpace(line)
			if tag == "" {
				continue
			}
			switch classifyTag(tag) {
			case SupportSupported:
				return SupportSupported
			case SupportOld:
				hasOldTag = true
			}
		}
	}

	// Shallow clones lack full commit history, so rev-list --count cannot
	// distinguish a newer checkout from an older one.
	shallow, err := platform.RunStdout(versionTimeout, versionMaxBytes, "git", "-C", omarchyPath, "rev-parse", "--is-shallow-repository")
	if err != nil || strings.TrimSpace(shallow) != "false" {
		return SupportUnverified
	}

	countOut, err := platform.RunStdout(versionTimeout, versionMaxBytes, "git", "-C", omarchyPath, "rev-list", "--count", "HEAD")
	if err != nil {
		return SupportUnverified
	}
	count, err := strconv.Atoi(strings.TrimSpace(countOut))
	if err != nil {
		return SupportUnverified
	}
	if count >= devBuildMinimum {
		return SupportSupported
	}
	if hasOldTag {
		return SupportOld
	}
	return SupportUnverified
}

func buildSupport(state SupportState, output string) Support {
	lines := SupportMessage(state, output)
	if lines == nil {
		lines = []string{}
	}
	return Support{State: state, Output: output, Lines: lines}
}
