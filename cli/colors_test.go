package cli

import (
	"encoding/json"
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
			captureStdout(t, func() { code = run() })
			if code != 1 {
				t.Errorf("exit code %d, want 1", code)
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
