package wallpaper

import (
	"os"
	"strconv"
	"strings"
	"sync"
)

// decodeGate limits the pixels of the images that are decoded and in use at
// the same time. Wails runs each call in its own goroutine, so a grid of
// large photos can otherwise decode all of them at once. Small images decode
// in parallel. A large image waits until the images before it are released.
var decodeGate = sync.OnceValue(func() *pixelGate {
	return newPixelGate(decodePixelLimit(availableMemory()))
})

// decodePixelLimit returns a quarter of the available memory, at 4 bytes for
// each pixel. The limit is never smaller than maxImagePixels, so one image of
// the largest allowed size always fits.
func decodePixelLimit(availableBytes int64) int64 {
	return max(availableBytes/4/4, maxImagePixels)
}

// availableMemory returns MemAvailable from /proc/meminfo in bytes. It
// returns 0 when the value cannot be read.
func availableMemory() int64 {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0
	}
	for _, line := range strings.Split(string(data), "\n") {
		rest, ok := strings.CutPrefix(line, "MemAvailable:")
		if !ok {
			continue
		}
		fields := strings.Fields(rest)
		if len(fields) == 0 {
			return 0
		}
		kb, err := strconv.ParseInt(fields[0], 10, 64)
		if err != nil {
			return 0
		}
		return kb * 1024
	}
	return 0
}

type pixelGate struct {
	mu    sync.Mutex
	freed *sync.Cond
	used  int64
	limit int64
}

func newPixelGate(limit int64) *pixelGate {
	g := &pixelGate{limit: limit}
	g.freed = sync.NewCond(&g.mu)
	return g
}

// acquire waits until pixels fit in the limit and reserves them. An image
// larger than the limit reserves the full limit. The returned function
// releases the reservation. A second call of it does nothing.
func (g *pixelGate) acquire(pixels int64) func() {
	pixels = max(1, min(pixels, g.limit))
	g.mu.Lock()
	for g.used+pixels > g.limit {
		g.freed.Wait()
	}
	g.used += pixels
	g.mu.Unlock()

	var once sync.Once
	return func() {
		once.Do(func() {
			g.mu.Lock()
			g.used -= pixels
			g.mu.Unlock()
			g.freed.Broadcast()
		})
	}
}
