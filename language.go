package main

import (
	"context"
	"time"

	"aether/internal/omarchy"

	wailsrt "github.com/wailsapp/wails/v2/pkg/runtime"
)

// languagePollInterval is how often Aether reads the Omarchy language file.
// omarchy-language replaces the file, so a poll is simpler than a file watch.
const languagePollInterval = 2 * time.Second

// GetLanguage returns the language code picked under Omarchy's
// Setup > Region > Language, or "en" when there is none.
func (a *App) GetLanguage() string {
	return omarchy.CurrentLanguage()
}

// watchLanguage emits "language-changed" with the new code each time the
// Omarchy language changes, so the frontend switches language live.
func (a *App) watchLanguage(ctx context.Context) {
	last := omarchy.CurrentLanguage()
	ticker := time.NewTicker(languagePollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			code := omarchy.CurrentLanguage()
			if code == last {
				continue
			}
			last = code
			wailsrt.EventsEmit(ctx, "language-changed", code)
		}
	}
}
