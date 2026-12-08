package ipc

import (
	"encoding/json"
	"os"
	"path/filepath"

	"aether/internal/platform"
)

const maxMessageBytes = 4 * 1024 * 1024

func DefaultSocketPath() string {
	if override := os.Getenv("AETHER_SOCKET"); override != "" {
		return override
	}
	return filepath.Join(platform.ConfigDir(), "editor.sock")
}

type Request struct {
	Cmd    string          `json:"cmd"`
	Params json.RawMessage `json:"params,omitempty"`
}

type Response struct {
	OK    bool            `json:"ok"`
	Error string          `json:"error,omitempty"`
	Data  json.RawMessage `json:"data,omitempty"`
}
