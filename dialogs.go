package main

import (
	"log"
	"runtime"

	"aether/internal/platform"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// GTK decides on its own whether a file dialog goes through
// xdg-desktop-portal. These helpers always ask the portal first, so the user
// gets their configured file picker, and fall back to the Wails dialog when it
// is missing.

func (a *App) openFileDialog(opts application.OpenFileDialogOptions) (string, error) {
	if path, ok := a.portalOpenFile(opts, false); ok {
		return path, nil
	}
	opts.CanChooseFiles = true
	return application.Get().Dialog.OpenFileWithOptions(&opts).PromptForSingleSelection()
}

func (a *App) openDirectoryDialog(opts application.OpenFileDialogOptions) (string, error) {
	if path, ok := a.portalOpenFile(opts, true); ok {
		return path, nil
	}
	opts.CanChooseDirectories = true
	return application.Get().Dialog.OpenFileWithOptions(&opts).PromptForSingleSelection()
}

// portalOpenFile reports ok=false when the portal could not be used, so the
// caller should show the Wails dialog instead. A cancelled pick is ok=true
// with an empty path.
func (a *App) portalOpenFile(opts application.OpenFileDialogOptions, directory bool) (string, bool) {
	if runtime.GOOS != "linux" {
		return "", false
	}
	filters := make([]platform.FileFilter, 0, len(opts.Filters))
	for _, f := range opts.Filters {
		filters = append(filters, platform.FileFilter{Name: f.DisplayName, Patterns: []string{f.Pattern}})
	}
	path, err := platform.PortalOpenFile(a.ctx, platform.FileChooserOptions{
		Title:         opts.Title,
		Directory:     directory,
		CurrentFolder: opts.Directory,
		Filters:       filters,
	})
	if a.ctx.Err() != nil {
		return "", true // Aether quits. Do not open a second dialog.
	}
	if err != nil {
		log.Printf("file chooser portal unavailable, using GTK dialog: %v", err)
		return "", false
	}
	return path, true
}

// saveFileDialog asks the portal for a save path first, then the Wails dialog.
// A cancel returns an empty path and no error.
func (a *App) saveFileDialog(opts application.SaveFileDialogOptions) (string, error) {
	if runtime.GOOS == "linux" {
		filters := make([]platform.FileFilter, 0, len(opts.Filters))
		for _, f := range opts.Filters {
			filters = append(filters, platform.FileFilter{Name: f.DisplayName, Patterns: []string{f.Pattern}})
		}
		path, err := platform.PortalSaveFile(a.ctx, platform.SaveFileOptions{
			Title:         opts.Title,
			CurrentFolder: opts.Directory,
			CurrentName:   opts.Filename,
			Filters:       filters,
		})
		if err == nil || a.ctx.Err() != nil {
			return path, nil
		}
		log.Printf("file chooser portal unavailable, using GTK dialog: %v", err)
	}
	return application.Get().Dialog.SaveFileWithOptions(&opts).PromptForSingleSelection()
}
