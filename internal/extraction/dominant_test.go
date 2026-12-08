package extraction

import (
	"testing"

	"aether/internal/color"
)

func repeatPixel(px color.RGB, n int) []color.RGB {
	out := make([]color.RGB, n)
	for i := range out {
		out[i] = px
	}
	return out
}

func TestDominantColorWeightsTwoColors(t *testing.T) {
	pixels := append(repeatPixel(color.RGB{R: 255}, 750), repeatPixel(color.RGB{B: 255}, 250)...)

	got, err := DominantColorWeights(pixels, 6)
	if err != nil {
		t.Fatalf("DominantColorWeights() error = %v", err)
	}
	if len(got) == 0 || len(got) > 6 {
		t.Fatalf("got %d entries, want 1 to 6", len(got))
	}
	sum := 0
	for i, c := range got {
		sum += c.Weight
		if i > 0 && c.Weight > got[i-1].Weight {
			t.Errorf("entry %d weight %d is above entry %d weight %d", i, c.Weight, i-1, got[i-1].Weight)
		}
	}
	if sum != 100 {
		t.Errorf("weights sum to %d, want 100", sum)
	}
	rgb := color.HexToRGB(got[0].Hex)
	if rgb.R <= 200 || rgb.B >= 60 {
		t.Errorf("first color %s is not red", got[0].Hex)
	}
	if got[0].Weight != 75 {
		t.Errorf("first weight = %d, want 75", got[0].Weight)
	}
}

func TestDominantColorWeightsLimitsEntries(t *testing.T) {
	var pixels []color.RGB
	for i := 0; i < 16; i++ {
		pixels = append(pixels, repeatPixel(color.RGB{R: float64(i * 16), G: float64(255 - i*16), B: float64(i * 8)}, 100)...)
	}
	got, err := DominantColorWeights(pixels, 6)
	if err != nil {
		t.Fatalf("DominantColorWeights() error = %v", err)
	}
	if len(got) > 6 {
		t.Fatalf("got %d entries, want 6 or fewer", len(got))
	}
	sum := 0
	for _, c := range got {
		sum += c.Weight
	}
	if sum != 100 {
		t.Errorf("weights sum to %d, want 100", sum)
	}
}

func TestDominantColorWeightsEmpty(t *testing.T) {
	if _, err := DominantColorWeights(nil, 6); err == nil {
		t.Fatal("want an error for no pixels")
	}
}
