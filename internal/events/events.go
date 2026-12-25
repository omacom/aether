// Package events sends events to the frontend. The GUI sets the emitter, so
// packages that emit do not link against Wails and its GTK libraries.
package events

import "sync/atomic"

// Emitter delivers one event with its payload. A nil payload means no data.
type Emitter func(name string, payload any)

var emitter atomic.Pointer[Emitter]

// SetEmitter sets the function that delivers events. Nil drops them.
func SetEmitter(e Emitter) {
	if e == nil {
		emitter.Store(nil)
		return
	}
	emitter.Store(&e)
}

// Emit sends an event. Without an emitter (CLI, tests) it does nothing.
func Emit(name string, payload any) {
	if e := emitter.Load(); e != nil {
		(*e)(name, payload)
	}
}
