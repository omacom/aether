package cli

import (
	"embed"
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func TestColorCommandsExpandShortHex(t *testing.T) {
	var code int
	out := captureStdout(t, func() { code = runContrast([]string{"#fff", "000", "--json"}) })
	var got struct {
		Ratio float64 `json:"ratio"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("parse %q: %v", out, err)
	}
	if code != 0 || got.Ratio < 20.9 {
		t.Errorf("contrast of #fff and 000: exit %d, ratio %v, want 0 and 21", code, got.Ratio)
	}
}

func TestColorCommandsRejectInvalidHex(t *testing.T) {
	isolateCLIEnv(t)
	tests := map[string]func() int{
		"color-convert":      func() int { return runColorConvert([]string{"white"}) },
		"color-info":         func() int { return runColorInfo([]string{"#12345"}) },
		"contrast first":     func() int { return runContrast([]string{"nope", "#000000"}) },
		"contrast second":    func() int { return runContrast([]string{"#000000", "#ffffffff"}) },
		"adjust-color":       func() int { return runAdjustColor([]string{"red"}) },
		"darken":             func() int { return runDarken([]string{"#ggg", "50"}) },
		"lighten":            func() int { return runLighten([]string{"", "50"}) },
		"palette-from-color": func() int { return runPaletteFromColor([]string{"blue"}) },
		"gradient start":     func() int { return runGradient([]string{"x", "#ffffff"}) },
		"set-color":          func() int { return RunIPC([]string{"set-color", "0", "white"}) },
		"gradient end":       func() int { return runGradient([]string{"#ffffff", "x", "--steps", "4"}) },
	}
	for name, run := range tests {
		t.Run(name, func(t *testing.T) {
			var code int
			errOut := captureStderr(t, func() { code = run() })
			if code != 1 {
				t.Errorf("exit code %d, want 1", code)
			}
			// A missing GUI socket also gives exit code 1.
			if !strings.Contains(errOut, "invalid color") {
				t.Errorf("stderr = %q, want an invalid color error", errOut)
			}
		})
	}
}

func TestParseHexArgExpandsEachChannel(t *testing.T) {
	got, err := parseHexArg("#1aF")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.EqualFold(got, "#11aaff") {
		t.Errorf("parseHexArg(#1aF) = %q, want #11aaff", got)
	}
}

// isolateCLIEnv keeps a test away from the user's files and a running GUI.
func isolateCLIEnv(t *testing.T) {
	t.Helper()
	for _, name := range []string{"HOME", "XDG_CONFIG_HOME", "XDG_CACHE_HOME", "XDG_RUNTIME_DIR"} {
		t.Setenv(name, t.TempDir())
	}
}

func TestPaletteCommandsRejectInvalidColor(t *testing.T) {
	isolateCLIEnv(t)
	const palette = `["#000000","white"]`
	tests := map[string]func() int{
		"adjust-palette": func() int { return runAdjustPalette([]string{palette}) },
		"palette-info":   func() int { return runPaletteInfo([]string{palette}) },
		"show-variables": func() int { return runShowVariables([]string{palette}, embed.FS{}) },
		"set-palette":    func() int { return RunIPC([]string{"set-palette", palette}) },
	}
	for name, run := range tests {
		t.Run(name, func(t *testing.T) {
			var code int
			errOut := captureStderr(t, func() { code = run() })
			if code != 1 || !strings.Contains(errOut, `invalid color "white"`) {
				t.Errorf("exit %d, stderr %q; want 1 and the invalid color", code, errOut)
			}
		})
	}
}

func TestParsePaletteArgExpandsShortHex(t *testing.T) {
	got, err := parsePaletteArg(`["#fff","1aF","#102030"]`)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"#ffffff", "#11aaFF", "#102030"}; !slices.Equal(got, want) {
		t.Errorf("parsePaletteArg() = %v, want %v", got, want)
	}
}

func TestSetPaletteSendsExpandedColors(t *testing.T) {
	_, requests := startIPCTestServer(t)
	var code int
	captureStdout(t, func() { code = RunIPC([]string{"set-palette", `["#fff","000"]`}) })
	if code != 0 {
		t.Fatalf("RunIPC() = %d, want 0", code)
	}
	req := <-requests
	if want := []string{"#ffffff", "#000000"}; !slices.Equal(req.Palette, want) {
		t.Errorf("palette = %v, want %v", req.Palette, want)
	}
}
