package extraction

import (
	"errors"
	"slices"
	"sync"

	"aether/internal/color"
)

// sampleCacheSize is the number of images whose pixel sample stays in memory.
// A sample has at most MaxPixelsToSample pixels, about 1.2 MB. The 23 mode
// previews of the editor and "Found in wallpaper" then share 1 decode. The
// previews also share 1 median cut.
const sampleCacheSize = 8

// sampleKey identifies the content of a file by its path, size and mtime.
type sampleKey struct {
	path    string
	size    int64
	modTime int64
}

// sample is the pixel sample of a file and the dominant colors of that sample.
// All callers share it, so no caller can change its slices.
type sample struct {
	pixels []color.RGB

	mu       sync.Mutex
	dominant map[int]func() dominantResult // by number of colors
}

// dominantResult is the result of ExtractDominantColorsFromPixels.
type dominantResult struct {
	colors []string
	counts []int
	err    error
}

// copyPixels returns a copy of the pixels that the caller can change.
func (s *sample) copyPixels() []color.RGB {
	return slices.Clone(s.pixels)
}

// dominantColors returns ExtractDominantColorsFromPixels of the sample. It
// computes the result once for each numColors, also when more callers ask at
// the same time. Each caller gets its own copy.
func (s *sample) dominantColors(numColors int) ([]string, []int, error) {
	s.mu.Lock()
	compute, ok := s.dominant[numColors]
	if !ok {
		compute = sync.OnceValue(func() (r dominantResult) {
			r.colors, r.counts, r.err = ExtractDominantColorsFromPixels(s.pixels, numColors)
			return r
		})
		if s.dominant == nil {
			s.dominant = map[int]func() dominantResult{}
		}
		s.dominant[numColors] = compute
	}
	s.mu.Unlock()
	r := compute()
	return slices.Clone(r.colors), slices.Clone(r.counts), r.err
}

// sampleCall is a decode in progress. Callers for the same key wait on done.
type sampleCall struct {
	done   chan struct{}
	sample *sample
	err    error
}

// errSampleFailed is the error of the waiting callers when load panics.
var errSampleFailed = errors.New("failed to sample image")

var (
	sampleMu    sync.Mutex
	sampleCache = map[sampleKey]*sample{}
	sampleOrder []sampleKey // least recently used first
	sampleCalls = map[sampleKey]*sampleCall{}
)

// cachedSample returns the sample for key. If no sample is cached, it calls
// load once, also when more callers ask for the same key at the same time.
// Errors are not cached.
// All callers get the same sample.
func cachedSample(key sampleKey, load func() ([]color.RGB, error)) (*sample, error) {
	sampleMu.Lock()
	if s, ok := sampleCache[key]; ok {
		touchSample(key)
		sampleMu.Unlock()
		return s, nil
	}
	if call, ok := sampleCalls[key]; ok {
		sampleMu.Unlock()
		<-call.done
		return call.sample, call.err
	}
	call := &sampleCall{done: make(chan struct{}), err: errSampleFailed}
	sampleCalls[key] = call
	sampleMu.Unlock()

	// Release the waiting callers also when load panics.
	defer func() {
		sampleMu.Lock()
		delete(sampleCalls, key)
		if call.err == nil {
			storeSample(key, call.sample)
		}
		sampleMu.Unlock()
		close(call.done)
	}()
	pixels, err := load()
	call.err = err
	if err != nil {
		return nil, err
	}
	call.sample = &sample{pixels: pixels}
	return call.sample, nil
}

// touchSample marks key as most recently used. Hold sampleMu.
func touchSample(key sampleKey) {
	if i := slices.Index(sampleOrder, key); i >= 0 {
		sampleOrder = append(slices.Delete(sampleOrder, i, i+1), key)
	}
}

// storeSample adds a sample and drops the least recently used one past
// sampleCacheSize. A new mtime or size of a path replaces its old sample.
// Hold sampleMu.
func storeSample(key sampleKey, s *sample) {
	for i := 0; i < len(sampleOrder); i++ {
		if sampleOrder[i].path == key.path {
			delete(sampleCache, sampleOrder[i])
			sampleOrder = slices.Delete(sampleOrder, i, i+1)
			i--
		}
	}
	sampleCache[key] = s
	sampleOrder = append(sampleOrder, key)
	for len(sampleOrder) > sampleCacheSize {
		delete(sampleCache, sampleOrder[0])
		sampleOrder = slices.Delete(sampleOrder, 0, 1)
	}
}
