package color

import (
	"math"
	"testing"
)

func heavyCreamPalette() map[string]string {
	return map[string]string{
		"background":         "#f5e2b9",
		"dark_background":    "#ebd39f",
		"darker_background":  "#dec185",
		"lighter_background": "#fbefd2",
		"foreground":         "#413a30",
		"dark_foreground":    "#685d50",
		"light_foreground":   "#574e42",
		"bright_foreground":  "#2f2a23",
		"muted":              "#8e7f68",
		"accent":             "#9b6d00",
		"selection":          "#f3c460",
		"red":                "#ce0000",
		"yellow":             "#b56100",
		"orange":             "#c84b00",
		"green":              "#637d00",
		"cyan":               "#008474",
		"blue":               "#33699e",
		"magenta":            "#b1386c",
		"brown":              "#964e26",
		"bright_red":         "#e00018",
		"bright_yellow":      "#b86b00",
		"bright_green":       "#718c00",
		"bright_cyan":        "#009281",
		"bright_blue":        "#3e77ae",
		"bright_magenta":     "#c04779",
	}
}

func infraredSnoozePalette() map[string]string {
	return map[string]string{
		"background":         "#150b0b",
		"dark_background":    "#0f0808",
		"darker_background":  "#090505",
		"lighter_background": "#211312",
		"foreground":         "#c2a08e",
		"dark_foreground":    "#896d65",
		"light_foreground":   "#b69684",
		"bright_foreground":  "#d8b8a2",
		"muted":              "#785c56",
		"accent":             "#cc432e",
		"selection":          "#3d1f1c",
		"red":                "#c2445f",
		"yellow":             "#c99a4a",
		"orange":             "#d27a3a",
		"green":              "#993223",
		"cyan":               "#b8603e",
		"blue":               "#c4865f",
		"magenta":            "#ad6670",
		"brown":              "#6b3f30",
		"bright_red":         "#d85c74",
		"bright_yellow":      "#dcb060",
		"bright_green":       "#cc432e",
		"bright_cyan":        "#c68065",
		"bright_blue":        "#d89c74",
		"bright_magenta":     "#c27b85",
	}
}

func TestShiftSurfacesOnlyPreservesTextAndANSI(t *testing.T) {
	base := heavyCreamPalette()
	shifts := map[string]GroupShift{
		GroupSurfaces: {
			Lightness:   0.04,
			ChromaScale: -0.35,
		},
	}
	shifted := ApplyGroupShifts(base, shifts, nil)

	if shifted["foreground"] != base["foreground"] {
		t.Fatalf("foreground mutated: got %s want %s", shifted["foreground"], base["foreground"])
	}
	if shifted["accent"] != base["accent"] {
		t.Fatalf("accent mutated: got %s want %s", shifted["accent"], base["accent"])
	}
	if shifted["red"] != base["red"] {
		t.Fatalf("red mutated: got %s want %s", shifted["red"], base["red"])
	}

	origBG := HexToOKLCH(base["background"])
	newBG := HexToOKLCH(shifted["background"])
	if newBG.L <= origBG.L {
		t.Fatalf("expected lighter background: orig L=%.3f new L=%.3f", origBG.L, newBG.L)
	}
	if newBG.C >= origBG.C {
		t.Fatalf("expected less yellow/chroma background: orig C=%.3f new C=%.3f", origBG.C, newBG.C)
	}
}

func TestLockedKeySkippedByShift(t *testing.T) {
	base := heavyCreamPalette()
	locked := map[string]bool{"background": true}
	shifted := ApplyGroupShifts(base, map[string]GroupShift{
		GroupAll: {Lightness: -0.1, ChromaScale: 0.3},
	}, locked)

	if shifted["background"] != base["background"] {
		t.Fatalf("locked background changed: %s != %s", shifted["background"], base["background"])
	}
	if shifted["dark_background"] == base["dark_background"] {
		t.Fatalf("unlocked dark_background should have shifted")
	}
}

func TestSurfaceSpreadWidensAndNarrowsSeparation(t *testing.T) {
	base := heavyCreamPalette()
	baseGap := math.Abs(HexToOKLab(base["background"]).L - HexToOKLab(base["dark_background"]).L)

	wider := ApplyGroupShifts(base, map[string]GroupShift{
		GroupSurfaces: {SurfaceSpread: 0.6},
	}, nil)
	widerGap := math.Abs(HexToOKLab(wider["background"]).L - HexToOKLab(wider["dark_background"]).L)
	if widerGap <= baseGap {
		t.Fatalf("expected wider surface gap: base=%.4f wider=%.4f", baseGap, widerGap)
	}

	narrower := ApplyGroupShifts(base, map[string]GroupShift{
		GroupSurfaces: {SurfaceSpread: -0.5},
	}, nil)
	narrowerGap := math.Abs(HexToOKLab(narrower["background"]).L - HexToOKLab(narrower["dark_background"]).L)
	if narrowerGap >= baseGap {
		t.Fatalf("expected narrower surface gap: base=%.4f narrower=%.4f", baseGap, narrowerGap)
	}
}

func TestColorDirectionShiftWarmsANSI(t *testing.T) {
	base := heavyCreamPalette()
	origBlue := HexToOKLab(base["blue"])
	shifted := ApplyGroupShifts(base, map[string]GroupShift{
		GroupANSI: {ShiftA: 0.08, ShiftB: 0.08},
	}, nil)
	warmedBlue := HexToOKLab(shifted["blue"])
	if warmedBlue.A <= origBlue.A || warmedBlue.B <= origBlue.B {
		t.Fatalf("expected blue to shift warmer (+a,+b): orig=(%.3f,%.3f) new=(%.3f,%.3f)",
			origBlue.A, origBlue.B, warmedBlue.A, warmedBlue.B)
	}
}

func TestAuditHeavyCreamAndInfraredSnooze(t *testing.T) {
	hc := AuditPalette(heavyCreamPalette(), DefaultAuditOptions())
	if len(hc.FailingContrast) != 0 {
		t.Fatalf("expected Heavy Cream contrast to pass, got failing: %+v", hc.FailingContrast)
	}
	if hc.ForegroundContrast < 7.0 {
		t.Fatalf("expected Heavy Cream fg contrast >= 7:1, got %.2f", hc.ForegroundContrast)
	}

	is := AuditPalette(infraredSnoozePalette(), DefaultAuditOptions())
	if len(is.BluishKeys) != 0 {
		t.Fatalf("expected Infrared Snooze to have zero bluish keys, got %v", is.BluishKeys)
	}
	if is.ForegroundContrast < 7.0 {
		t.Fatalf("expected Infrared Snooze fg contrast >= 7:1, got %.2f", is.ForegroundContrast)
	}
	if is.ForegroundLuminance > 45.0 {
		t.Fatalf("expected Infrared Snooze dim foreground luminance <= 45%%, got %.1f%%", is.ForegroundLuminance)
	}
	if len(is.FailingContrast) != 2 {
		t.Fatalf("expected Infrared Snooze deep green & brown to flag below 3:1, got %+v", is.FailingContrast)
	}
}

func TestFixContrastRepairsLowContrastColors(t *testing.T) {
	pal := heavyCreamPalette()
	pal["bright_green"] = "#99bb22"
	pal["bright_cyan"] = "#44ccbb"

	before := AuditPalette(pal, DefaultAuditOptions())
	if len(before.FailingContrast) < 2 {
		t.Fatalf("expected test palette to fail contrast, got %+v", before.FailingContrast)
	}

	fixed, changed := FixContrast(pal, nil, DefaultAuditOptions())
	if len(changed) < 2 {
		t.Fatalf("expected at least 2 fixed keys, got %v", changed)
	}

	after := AuditPalette(fixed, DefaultAuditOptions())
	if len(after.FailingContrast) != 0 {
		t.Fatalf("expected fixed palette to pass all contrast checks, still failing: %+v", after.FailingContrast)
	}
}
