package extraction

import (
	"errors"
	"fmt"
	"image"
	stdcolor "image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"aether/internal/color"
)

func resetSampleCache(t *testing.T) {
	t.Helper()
	clear := func() {
		sampleMu.Lock()
		sampleCache = map[sampleKey]*sample{}
		sampleOrder = nil
		sampleCalls = map[sampleKey]*sampleCall{}
		sampleMu.Unlock()
	}
	clear()
	t.Cleanup(clear)
}

func TestCachedSampleLoadsOnceForConcurrentCallers(t *testing.T) {
	resetSampleCache(t)
	key := sampleKey{path: "/wallpaper.jpg", size: 1, modTime: 1}
	var loads atomic.Int32
	unblock := make(chan struct{})
	load := func() ([]color.RGB, error) {
		loads.Add(1)
		<-unblock
		return []color.RGB{{R: 10, G: 20, B: 30}}, nil
	}

	const callers = 8
	results := make([][]color.RGB, callers)
	var wg sync.WaitGroup
	for i := range callers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s, err := cachedSample(key, load)
			if err != nil {
				t.Error(err)
				return
			}
			results[i] = s.copyPixels()
		}()
	}
	// Let all callers reach the cache before the decode ends.
	time.Sleep(50 * time.Millisecond)
	close(unblock)
	wg.Wait()

	if n := loads.Load(); n != 1 {
		t.Fatalf("load ran %d times; want 1", n)
	}
	results[0][0].R = 99
	for i, px := range results[1:] {
		if len(px) != 1 || px[0].R != 10 {
			t.Fatalf("caller %d got %v; want its own copy of the sample", i+1, px)
		}
	}
	if s, _ := cachedSample(key, load); s.pixels[0].R != 10 || loads.Load() != 1 {
		t.Errorf("cached sample = %v after %d loads; want the unchanged sample from 1 load", s.pixels, loads.Load())
	}
}

func TestCachedSampleDoesNotKeepErrors(t *testing.T) {
	resetSampleCache(t)
	key := sampleKey{path: "/broken.jpg", size: 1, modTime: 1}
	if _, err := cachedSample(key, func() ([]color.RGB, error) { return nil, errors.New("decode failed") }); err == nil {
		t.Fatal("cachedSample returned no error")
	}
	s, err := cachedSample(key, func() ([]color.RGB, error) { return []color.RGB{{}}, nil })
	if err != nil || len(s.pixels) != 1 {
		t.Errorf("second call = %v, %v; want a new load after the error", s, err)
	}
}

func TestCachedSampleReleasesWaitersWhenLoadPanics(t *testing.T) {
	resetSampleCache(t)
	key := sampleKey{path: "/panic.jpg", size: 1, modTime: 1}
	started := make(chan struct{})
	unblock := make(chan struct{})
	go func() {
		defer func() { _ = recover() }()
		cachedSample(key, func() ([]color.RGB, error) {
			close(started)
			<-unblock
			panic("decoder bug")
		})
	}()
	<-started

	waiter := make(chan error)
	go func() {
		_, err := cachedSample(key, func() ([]color.RGB, error) {
			t.Error("the waiter ran its own load during the first load")
			return nil, nil
		})
		waiter <- err
	}()
	time.Sleep(50 * time.Millisecond)
	close(unblock)
	select {
	case err := <-waiter:
		if !errors.Is(err, errSampleFailed) {
			t.Errorf("waiter error = %v; want errSampleFailed", err)
		}
	case <-time.After(time.Second):
		t.Fatal("waiter blocked after the load panicked")
	}

	s, err := cachedSample(key, func() ([]color.RGB, error) { return []color.RGB{{}}, nil })
	if err != nil || len(s.pixels) != 1 {
		t.Errorf("call after the panic = %v, %v; want a new load", s, err)
	}
}

func TestCachedSampleDropsLeastRecentlyUsed(t *testing.T) {
	resetSampleCache(t)
	keys := make([]sampleKey, sampleCacheSize+1)
	for i := range keys {
		keys[i] = sampleKey{path: fmt.Sprintf("/%d.jpg", i), size: 1, modTime: 1}
	}
	sample := func() ([]color.RGB, error) { return []color.RGB{{}}, nil }
	for _, k := range keys[:sampleCacheSize] {
		cachedSample(k, sample)
	}
	cachedSample(keys[0], sample) // keys[0] is now the most recently used.
	cachedSample(keys[sampleCacheSize], sample)

	sampleMu.Lock()
	_, kept := sampleCache[keys[0]]
	_, dropped := sampleCache[keys[1]]
	n := len(sampleCache)
	sampleMu.Unlock()
	if !kept || dropped || n != sampleCacheSize {
		t.Errorf("kept keys[0] = %v, kept keys[1] = %v, size = %d; want true, false, %d", kept, dropped, n, sampleCacheSize)
	}
}

func TestLoadAndSamplePixelsReloadsChangedFile(t *testing.T) {
	resetSampleCache(t)
	path := filepath.Join(t.TempDir(), "wallpaper.png")
	writeSolid := func(c stdcolor.NRGBA, mtime time.Time) {
		t.Helper()
		img := image.NewNRGBA(image.Rect(0, 0, 64, 64))
		for i := 0; i < len(img.Pix); i += 4 {
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = c.R, c.G, c.B, c.A
		}
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, mtime, mtime); err != nil {
			t.Fatal(err)
		}
	}

	base := time.Now().Add(-time.Hour)
	writeSolid(stdcolor.NRGBA{R: 255, A: 255}, base)
	px, err := LoadAndSamplePixels(path)
	if err != nil || px[0].R != 255 {
		t.Fatalf("first sample = %v, %v; want red pixels", px[:1], err)
	}

	writeSolid(stdcolor.NRGBA{B: 255, A: 255}, base.Add(time.Second))
	px, err = LoadAndSamplePixels(path)
	if err != nil || px[0].B != 255 || px[0].R != 0 {
		t.Fatalf("sample after the file changed = %v, %v; want blue pixels", px[:1], err)
	}
	sampleMu.Lock()
	n := len(sampleCache)
	sampleMu.Unlock()
	if n != 1 {
		t.Errorf("cache holds %d samples for 1 path; want 1", n)
	}
}

func TestDominantColorsSharedResultAndChangedFile(t *testing.T) {
	resetSampleCache(t)
	path := filepath.Join(t.TempDir(), "wallpaper.png")
	write := func(c stdcolor.NRGBA, mtime time.Time) {
		t.Helper()
		img := image.NewNRGBA(image.Rect(0, 0, 64, 64))
		for i := 0; i < len(img.Pix); i += 4 {
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = c.R, c.G, c.B, c.A
		}
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, mtime, mtime); err != nil {
			t.Fatal(err)
		}
	}
	get := func() ([]string, []int) {
		t.Helper()
		colors, counts, err := ExtractDominantColors(path, DominantColorsToExtract)
		if err != nil {
			t.Fatal(err)
		}
		return colors, counts
	}

	base := time.Now().Add(-time.Hour)
	write(stdcolor.NRGBA{R: 255, A: 255}, base)
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			colors, counts, err := ExtractDominantColors(path, DominantColorsToExtract)
			if err != nil {
				t.Error(err)
				return
			}
			// A change by one caller must not reach the others.
			colors[0], counts[0] = "changed", -1
		}()
	}
	wg.Wait()
	colors, counts := get()
	if colors[0] != "#FF0000" || counts[0] < 1 {
		t.Fatalf("dominant colors = %v %v; want the unchanged red", colors, counts)
	}

	write(stdcolor.NRGBA{B: 255, A: 255}, base.Add(time.Second))
	if colors, _ := get(); !strings.HasSuffix(colors[0], "FF") || strings.HasPrefix(colors[0], "#FF") {
		t.Fatalf("dominant colors after the file changed = %v; want blue", colors)
	}
}
