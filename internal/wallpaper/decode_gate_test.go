package wallpaper

import (
	"testing"
	"time"
)

func TestDecodePixelLimit(t *testing.T) {
	if got := decodePixelLimit(0); got != maxImagePixels {
		t.Errorf("decodePixelLimit(0) = %d; want maxImagePixels %d", got, maxImagePixels)
	}
	const available = 16 << 30
	if got, want := decodePixelLimit(available), int64(available/16); got != want {
		t.Errorf("decodePixelLimit(16 GiB) = %d; want %d", got, want)
	}
}

func TestPixelGateWaitsForRelease(t *testing.T) {
	g := newPixelGate(100)
	releaseFirst := g.acquire(80)

	acquired := make(chan func())
	go func() { acquired <- g.acquire(50) }()
	select {
	case <-acquired:
		t.Fatal("second image decoded while the first one used the limit")
	case <-time.After(50 * time.Millisecond):
	}

	releaseFirst()
	releaseFirst() // A second release must not free the pixels again.
	select {
	case releaseSecond := <-acquired:
		releaseSecond()
	case <-time.After(time.Second):
		t.Fatal("second image did not decode after the first one was released")
	}
	if g.used != 0 {
		t.Errorf("used = %d after all releases; want 0", g.used)
	}
}

func TestPixelGateAcceptsImageLargerThanLimit(t *testing.T) {
	g := newPixelGate(100)
	done := make(chan func())
	go func() { done <- g.acquire(1000) }()
	select {
	case release := <-done:
		if g.used != 100 {
			t.Errorf("used = %d; want the full limit 100", g.used)
		}
		release()
	case <-time.After(time.Second):
		t.Fatal("an image larger than the limit waited forever")
	}
}
