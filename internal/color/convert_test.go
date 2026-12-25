package color

import "testing"

func TestHexToRGB(t *testing.T) {
	for _, tc := range []struct {
		hex  string
		want RGB
	}{
		{"#1aF", RGB{R: 17, G: 170, B: 255}},
		{"#fff", RGB{R: 255, G: 255, B: 255}},
		{"#1a2b3c", RGB{R: 26, G: 43, B: 60}},
		{"1a2b3c", RGB{R: 26, G: 43, B: 60}},
		// The short form needs the #, as in IsHexColor.
		{"add", RGB{}},
		{"#ffff", RGB{}},
	} {
		if got := HexToRGB(tc.hex); got != tc.want {
			t.Errorf("HexToRGB(%q) = %+v, want %+v", tc.hex, got, tc.want)
		}
	}
}
