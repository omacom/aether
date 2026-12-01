package omarchy

import (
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

	pkgrel = `(?:-\d+(?:\.\d+)?)?`
)

var (
	releasePattern   = regexp.MustCompile(`^(\d+)\.(\d+)\.(\d+)` + pkgrel + `$`)
	candidatePattern = regexp.MustCompile(`^(\d+)\.(\d+)\.(\d+)rc\d+` + pkgrel + `$`)
	devBuildPattern  = regexp.MustCompile(`^\d+\.\d+\.\d+\.r(\d+)\.g[0-9a-fA-F]+` + pkgrel + `$`)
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
// SupportSupported, SupportOld or SupportUnreadable.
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
	return SupportUnreadable
}

const (
	supportLine1       = "Aether needs Omarchy 4.5 or later"
	supportUpdateLine  = "To update Omarchy, run omarchy-update in a terminal. Then start Aether again."
	supportInstallLine = "Install Omarchy 4.5 or later. Then start Aether again."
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
	if state == SupportUnreadable {
		output = ""
	}
	return buildSupport(state, output)
}

func buildSupport(state SupportState, output string) Support {
	lines := SupportMessage(state, output)
	if lines == nil {
		lines = []string{}
	}
	return Support{State: state, Output: output, Lines: lines}
}
