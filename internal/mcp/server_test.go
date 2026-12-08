package mcp_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aether/internal/color"
	"aether/internal/mcp"
	"aether/internal/omarchy"
	"aether/ipc"
)

type fakeDispatcher struct {
	colors map[string]string
	mode   string
	dir    string
}

func (f *fakeDispatcher) HandleIPC(req ipc.Request) ipc.Response {
	switch req.Cmd {
	case "get_state":
		data, _ := json.Marshal(map[string]interface{}{
			"themeName": "heavy-cream",
			"mode":      f.mode,
			"colors":    f.colors,
			"audit":     color.AuditPalette(f.colors, color.DefaultAuditOptions()),
		})
		return ipc.Response{OK: true, Data: data}
	case "open_theme":
		var p struct {
			Theme string `json:"theme"`
		}
		_ = json.Unmarshal(req.Params, &p)
		loaded, err := omarchy.LoadEditorTheme(p.Theme)
		if err != nil {
			return ipc.Response{OK: false, Error: err.Error()}
		}
		f.colors = loaded.Colors
		f.mode = loaded.Mode
		f.dir = loaded.Dir
		data, _ := json.Marshal(loaded)
		return ipc.Response{OK: true, Data: data}
	case "shift_colors":
		var p struct {
			Group       string  `json:"group"`
			Lightness   float64 `json:"lightness"`
			ChromaScale float64 `json:"chroma_scale"`
		}
		_ = json.Unmarshal(req.Params, &p)
		f.colors = color.ApplyGroupShifts(f.colors, map[string]color.GroupShift{
			p.Group: {Lightness: p.Lightness, ChromaScale: p.ChromaScale},
		}, nil)
		data, _ := json.Marshal(map[string]interface{}{"colors": f.colors})
		return ipc.Response{OK: true, Data: data}
	default:
		return ipc.Response{OK: false, Error: "unhandled: " + req.Cmd}
	}
}

func TestMCPProtocolAndTools(t *testing.T) {
	themeDir := t.TempDir()
	colorsToml := `mode = "light"
background = "#f5e2b9"
dark_background = "#ebd39f"
darker_background = "#dec185"
lighter_background = "#fbefd2"
foreground = "#413a30"
accent = "#9b6d00"
selection = "#f3c460"
muted = "#8e7f68"
red = "#ce0000"
`
	if err := os.WriteFile(filepath.Join(themeDir, "colors.toml"), []byte(colorsToml), 0o644); err != nil {
		t.Fatal(err)
	}

	sockPath := filepath.Join(t.TempDir(), "test.sock")
	disp := &fakeDispatcher{colors: map[string]string{}, mode: "light"}
	ipcSrv, err := ipc.NewServer(sockPath, disp)
	if err != nil {
		t.Fatalf("ipc.NewServer: %v", err)
	}
	defer ipcSrv.Close()

	mcpSrv := mcp.NewServerWithSocket("test", sockPath, nil)

	reqs := []string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"open_theme","arguments":{"theme":"` + themeDir + `"}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"shift_colors","arguments":{"group":"surfaces","lightness":0.04,"chroma_scale":-0.3}}}`,
		`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"audit_palette","arguments":{"theme":"` + themeDir + `"}}}`,
	}

	var out bytes.Buffer
	if err := mcpSrv.Serve(strings.NewReader(strings.Join(reqs, "\n")+"\n"), &out); err != nil {
		t.Fatalf("Serve failed: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 5 {
		t.Fatalf("expected 5 JSON-RPC responses (notification skipped), got %d:\n%s", len(lines), out.String())
	}

	var initResp struct {
		Result struct {
			ProtocolVersion string `json:"protocolVersion"`
			ServerInfo      struct {
				Name string `json:"name"`
			} `json:"serverInfo"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(lines[0]), &initResp); err != nil {
		t.Fatal(err)
	}
	if initResp.Result.ServerInfo.Name != "aether" {
		t.Fatalf("unexpected serverInfo: %+v", initResp.Result.ServerInfo)
	}

	var listResp struct {
		Result struct {
			Tools []struct {
				Name string `json:"name"`
			} `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(lines[1]), &listResp); err != nil {
		t.Fatal(err)
	}
	if len(listResp.Result.Tools) < 12 {
		t.Fatalf("expected at least 12 MCP tools, got %d", len(listResp.Result.Tools))
	}

	var shiftResp struct {
		Result struct {
			IsError bool `json:"isError"`
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(lines[3]), &shiftResp); err != nil {
		t.Fatal(err)
	}
	if shiftResp.Result.IsError {
		t.Fatalf("shift_colors returned error: %+v", shiftResp.Result.Content)
	}
	if disp.colors["background"] == "#f5e2b9" {
		t.Fatalf("expected background to shift from #f5e2b9")
	}
	if disp.colors["foreground"] != "#413a30" {
		t.Fatalf("expected foreground untouched by surfaces shift, got %s", disp.colors["foreground"])
	}

	var auditResp struct {
		Result struct {
			IsError bool `json:"isError"`
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(lines[4]), &auditResp); err != nil {
		t.Fatal(err)
	}
	if auditResp.Result.IsError || !strings.Contains(auditResp.Result.Content[0].Text, "foregroundContrast") {
		t.Fatalf("unexpected audit response: %+v", auditResp.Result)
	}
}
