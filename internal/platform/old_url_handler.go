package platform

import (
	"os"
	"path/filepath"
	"regexp"
)

// Aether 5.3.0 and earlier installed this file to open web links.
const oldURLHandlerFile = "li.oever.aether.url-handler.desktop"

// The Exec line that Aether wrote. The Makefile has the same rule.
var oldURLHandlerExec = regexp.MustCompile(`(?m)^Exec=("([^"\n]*/)?aether[^/"\n]*"|([^ "\n]*/)?aether[^/ "\n]*) --handle-url( |$)`)

// RemoveOldURLHandler removes the desktop file of the old web links. It keeps a
// file that Aether did not write, and each link. mimeapps.list stays as it is,
// because a default that names a missing file has no effect.
func RemoveOldURLHandler() error {
	dataDir := os.Getenv("XDG_DATA_HOME")
	if dataDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		dataDir = filepath.Join(home, ".local", "share")
	}
	path := filepath.Join(dataDir, "applications", oldURLHandlerFile)
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil || !info.Mode().IsRegular() {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil || !oldURLHandlerExec.Match(data) {
		return err
	}
	return os.Remove(path)
}
