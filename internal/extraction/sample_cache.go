package extraction

import (
	"errors"
	"slices"
	"sync"

	"aether/internal/color"
)

// sampleCacheSize is the number of images whose pixel sample stays in memory.
// A sample has at most MaxPixelsToSample pixels, about 1.2 MB. The 23 mode
// previews of the editor and "Found in wallpaper" then share 1 decode.
const sampleCacheSize = 8

// sampleKey identifies the content of a file by its path, size and mtime.
type sampleKey struct {
	path    string
	size    int64
	modTime int64
}

// sampleCall is a decode in progress. Callers for the same key wait on done.
type sampleCall struct {
	done   chan struct{}
	pixels []color.RGB
	err    error
}

// errSampleFailed is the error of the waiting callers when load panics.
var errSampleFailed = errors.New("failed to sample image")

var (
	sampleMu    sync.Mutex
	sampleCache = map[sampleKey][]color.RGB{}
	sampleOrder []sampleKey // least recently used first
	sampleCalls = map[sampleKey]*sampleCall{}
)

// cachedSample returns the sample for key. If no sample is cached, it calls
// load once, also when more callers ask for the same key at the same time.
// Errors are not cached. Each caller gets its own copy of the pixels.
func cachedSample(key sampleKey, load func() ([]color.RGB, error)) ([]color.RGB, error) {
	sampleMu.Lock()
	if pixels, ok := sampleCache[key]; ok {
		touchSample(key)
		sampleMu.Unlock()
		return slices.Clone(pixels), nil
	}
	if call, ok := sampleCalls[key]; ok {
		sampleMu.Unlock()
		<-call.done
		if call.err != nil {
			return nil, call.err
		}
		return slices.Clone(call.pixels), nil
	}
	call := &sampleCall{done: make(chan struct{}), err: errSampleFailed}
	sampleCalls[key] = call
	sampleMu.Unlock()

	// Release the waiting callers also when load panics.
	defer func() {
		sampleMu.Lock()
		delete(sampleCalls, key)
		if call.err == nil {
			storeSample(key, call.pixels)
		}
		sampleMu.Unlock()
		close(call.done)
	}()
	call.pixels, call.err = load()
	if call.err != nil {
		return nil, call.err
	}
	return slices.Clone(call.pixels), nil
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
func storeSample(key sampleKey, pixels []color.RGB) {
	for i := 0; i < len(sampleOrder); i++ {
		if sampleOrder[i].path == key.path {
			delete(sampleCache, sampleOrder[i])
			sampleOrder = slices.Delete(sampleOrder, i, i+1)
			i--
		}
	}
	sampleCache[key] = pixels
	sampleOrder = append(sampleOrder, key)
	for len(sampleOrder) > sampleCacheSize {
		delete(sampleCache, sampleOrder[0])
		sampleOrder = slices.Delete(sampleOrder, 0, 1)
	}
}
