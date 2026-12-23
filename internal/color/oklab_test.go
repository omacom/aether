package color

import "testing"

func TestChannelToLinearMatchesFormula(t *testing.T) {
	for i := -100; i <= 2600; i++ {
		v := float64(i) / 10
		if got, want := channelToLinear(v), srgbToLinear(v/255.0); got != want {
			t.Fatalf("channelToLinear(%v) = %v, want %v", v, got, want)
		}
	}
}
