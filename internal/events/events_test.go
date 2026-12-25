package events

import "testing"

func TestEmitWithoutEmitterDoesNothing(t *testing.T) {
	SetEmitter(nil)
	Emit("ignored", 1)
}

func TestEmitDeliversNameAndPayload(t *testing.T) {
	var name string
	var payload any
	SetEmitter(func(n string, p any) { name, payload = n, p })
	t.Cleanup(func() { SetEmitter(nil) })

	Emit("theme-colors-changed", "x")

	if name != "theme-colors-changed" || payload != "x" {
		t.Fatalf("got %q %v", name, payload)
	}
}
