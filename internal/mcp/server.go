package mcp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"

	"aether/internal/color"
	"aether/internal/omarchy"
	"aether/ipc"
)

const ProtocolVersion = "2024-11-05"

type Server struct {
	version  string
	sockPath string
	launcher func(theme string) error
}

func NewServer(version string) *Server {
	s := &Server{
		version:  version,
		sockPath: ipc.DefaultSocketPath(),
	}
	s.launcher = s.defaultLaunchGUI
	return s
}

func NewServerWithSocket(version, sockPath string, launcher func(theme string) error) *Server {
	s := &Server{
		version:  version,
		sockPath: sockPath,
		launcher: launcher,
	}
	if s.launcher == nil {
		s.launcher = s.defaultLaunchGUI
	}
	return s
}

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  interface{}     `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type toolDefinition struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	InputSchema map[string]interface{} `json:"inputSchema"`
}

type toolContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type toolCallResult struct {
	Content []toolContent `json:"content"`
	IsError bool          `json:"isError,omitempty"`
}

func (s *Server) Serve(in io.Reader, out io.Writer) error {
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	enc := json.NewEncoder(out)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		var req rpcRequest
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			_ = enc.Encode(rpcResponse{
				JSONRPC: "2.0",
				Error:   &rpcError{Code: -32700, Message: "parse error: " + err.Error()},
			})
			continue
		}

		resp := s.handleRequest(req)
		if resp == nil {
			continue
		}
		if err := enc.Encode(resp); err != nil {
			return err
		}
	}
	return scanner.Err()
}

func (s *Server) handleRequest(req rpcRequest) *rpcResponse {
	isNotification := len(req.ID) == 0 || string(req.ID) == "null"

	switch req.Method {
	case "initialize":
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]interface{}{
				"protocolVersion": ProtocolVersion,
				"capabilities": map[string]interface{}{
					"tools": map[string]interface{}{},
				},
				"serverInfo": map[string]interface{}{
					"name":    "aether",
					"version": s.version,
				},
			},
		}

	case "notifications/initialized", "notifications/cancelled":
		return nil

	case "ping":
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  map[string]interface{}{},
		}

	case "tools/list":
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]interface{}{
				"tools": toolDefinitions(),
			},
		}

	case "tools/call":
		var params struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &params); err != nil {
			return &rpcResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &rpcError{Code: -32602, Message: "invalid params: " + err.Error()},
			}
		}
		result := s.callTool(params.Name, params.Arguments)
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  result,
		}

	default:
		if isNotification {
			return nil
		}
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &rpcError{Code: -32601, Message: "method not found: " + req.Method},
		}
	}
}

func jsonTextResult(v interface{}) toolCallResult {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return errorResult(err.Error())
	}
	return toolCallResult{
		Content: []toolContent{{Type: "text", Text: string(data)}},
	}
}

func errorResult(msg string) toolCallResult {
	return toolCallResult{
		Content: []toolContent{{Type: "text", Text: msg}},
		IsError: true,
	}
}

func (s *Server) sendIPC(cmd string, params json.RawMessage) toolCallResult {
	resp, err := ipc.Send(s.sockPath, ipc.Request{Cmd: cmd, Params: params})
	if err != nil {
		return errorResult(err.Error() + ". Call launch_editor or open_theme to start the Aether editor window.")
	}
	if !resp.OK {
		return errorResult(resp.Error)
	}
	var pretty interface{}
	if err := json.Unmarshal(resp.Data, &pretty); err == nil {
		return jsonTextResult(pretty)
	}
	return toolCallResult{
		Content: []toolContent{{Type: "text", Text: string(resp.Data)}},
	}
}

func (s *Server) defaultLaunchGUI(theme string) error {
	if os.Getenv("WAYLAND_DISPLAY") == "" && os.Getenv("DISPLAY") == "" {
		return fmt.Errorf("no graphical display detected (WAYLAND_DISPLAY and DISPLAY are unset)")
	}
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("locate executable: %w", err)
	}
	var args []string
	if theme != "" {
		args = append(args, "--theme", theme)
	}
	cmd := exec.Command(exe, args...)
	cmd.Stdin = nil
	cmd.Stdout = nil
	cmd.Stderr = os.Stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start aether editor: %w", err)
	}
	_ = cmd.Process.Release()

	deadline := time.Now().Add(6 * time.Second)
	for time.Now().Before(deadline) {
		if ipc.IsRunningAt(s.sockPath) {
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return fmt.Errorf("timed out waiting for Aether editor IPC socket at %s", s.sockPath)
}

func (s *Server) callTool(name string, args json.RawMessage) toolCallResult {
	if len(args) == 0 {
		args = json.RawMessage(`{}`)
	}

	switch name {
	case "launch_editor":
		var p struct {
			Theme string `json:"theme"`
		}
		if err := json.Unmarshal(args, &p); err != nil {
			return errorResult("invalid arguments: " + err.Error())
		}
		if !ipc.IsRunningAt(s.sockPath) {
			if err := s.launcher(p.Theme); err != nil {
				return errorResult(err.Error())
			}
		} else if p.Theme != "" {
			return s.sendIPC("open_theme", args)
		}
		return s.sendIPC("get_state", nil)

	case "list_themes":
		if ipc.IsRunningAt(s.sockPath) {
			return s.sendIPC("list_themes", nil)
		}
		themes, err := omarchy.ListThemeSummaries()
		if err != nil {
			return errorResult(err.Error())
		}
		return jsonTextResult(themes)

	case "open_theme":
		var p struct {
			Theme string `json:"theme"`
		}
		if err := json.Unmarshal(args, &p); err != nil {
			return errorResult("invalid arguments: " + err.Error())
		}
		if !ipc.IsRunningAt(s.sockPath) {
			if err := s.launcher(p.Theme); err != nil {
				return errorResult(err.Error())
			}
			return s.sendIPC("get_state", nil)
		}
		return s.sendIPC("open_theme", args)

	case "get_state":
		return s.sendIPC("get_state", nil)

	case "set_colors":
		return s.sendIPC("set_colors", args)

	case "shift_colors":
		return s.sendIPC("shift_colors", args)

	case "reset_shifts":
		return s.sendIPC("reset_shifts", args)

	case "push_variants":
		return s.sendIPC("push_variants", args)

	case "select_variant":
		return s.sendIPC("select_variant", args)

	case "set_locked":
		return s.sendIPC("set_locked", args)

	case "set_wallpaper":
		return s.sendIPC("set_wallpaper", args)

	case "audit_palette":
		var p struct {
			Theme           string  `json:"theme"`
			MinDE           float64 `json:"min_de"`
			MinFgContrast   float64 `json:"min_fg_contrast"`
			MinAnsiContrast float64 `json:"min_ansi_contrast"`
			Fix             bool    `json:"fix"`
		}
		if err := json.Unmarshal(args, &p); err != nil {
			return errorResult("invalid arguments: " + err.Error())
		}
		if p.Theme != "" && !p.Fix {
			loaded, err := omarchy.LoadEditorTheme(p.Theme)
			if err != nil {
				return errorResult(err.Error())
			}
			opts := color.AuditOptions{
				MinDE:           p.MinDE,
				MinFgContrast:   p.MinFgContrast,
				MinAnsiContrast: p.MinAnsiContrast,
			}
			return jsonTextResult(color.AuditPalette(loaded.Colors, opts))
		}
		return s.sendIPC("audit_palette", args)

	case "list_override_apps":
		return jsonTextResult(omarchy.ListOverrideApps())

	case "set_app_overrides":
		return s.sendIPC("set_app_overrides", args)

	case "extract_from_wallpaper":
		return s.sendIPC("extract_from_wallpaper", args)

	case "save_theme":
		return s.sendIPC("save_theme", args)

	case "apply_preview":
		return s.sendIPC("apply_preview", args)

	default:
		return errorResult("unknown tool: " + name)
	}
}

func toolDefinitions() []toolDefinition {
	return []toolDefinition{
		{
			Name:        "launch_editor",
			Description: "Launch the Aether palette editor window if not running, optionally opening an Omarchy theme by name or directory path. Returns the live editor state.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"theme": map[string]interface{}{
						"type":        "string",
						"description": "Optional Omarchy theme slug (e.g. 'heavy-cream', 'infrared-snooze') or path to a theme folder / colors.toml.",
					},
				},
			},
		},
		{
			Name:        "list_themes",
			Description: "List installed Omarchy themes with their paths (resolving symlinks to git repos), light/dark mode, key colors, and active status.",
			InputSchema: map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
			},
		},
		{
			Name:        "open_theme",
			Description: "Open an Omarchy theme by name (e.g. 'heavy-cream', 'infrared-snooze') or path in the live Aether editor. Launches the editor window automatically if closed.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"theme": map[string]interface{}{
						"type":        "string",
						"description": "Theme slug, display name, directory path, or colors.toml file path.",
					},
				},
				"required": []string{"theme"},
			},
		},
		{
			Name:        "get_state",
			Description: "Read the current live editor state: open theme metadata, mode, all semantic colors, active per-group shifts, locked keys, variants, wallpaper, dirty status, and full contrast/dE/bluish audit report.",
			InputSchema: map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
			},
		},
		{
			Name:        "set_colors",
			Description: "Set specific semantic colors.toml keys by name (e.g. background, dark_background, darker_background, lighter_background, foreground, accent, selection, muted, red..bright_magenta), mode, or native keys like hyprland_active_border.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"colors": map[string]interface{}{
						"type":                 "object",
						"additionalProperties": map[string]interface{}{"type": "string"},
						"description":          "Map of semantic key names to #rrggbb hex values.",
					},
					"mode": map[string]interface{}{
						"type": "string",
						"enum": []string{"light", "dark"},
					},
					"native_colors": map[string]interface{}{
						"type":                 "object",
						"additionalProperties": map[string]interface{}{"type": "string"},
						"description":          "Extra non-hex keys in colors.toml such as hyprland_active_border.",
					},
				},
			},
		},
		{
			Name:        "shift_colors",
			Description: "Shift a color group ('all', 'surfaces', 'text', 'ui', 'ansi') or explicit list of keys in perceptually uniform OKLab/OKLCH space. Updates the live GUI so the user can inspect and refine directly by dragging.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"group": map[string]interface{}{
						"type":        "string",
						"enum":        []string{"all", "surfaces", "text", "ui", "ansi"},
						"description": "Target color group. Defaults to 'all'.",
					},
					"keys": map[string]interface{}{
						"type":        "array",
						"items":       map[string]interface{}{"type": "string"},
						"description": "Optional explicit list of keys to shift instead of a named group.",
					},
					"lightness": map[string]interface{}{
						"type":        "number",
						"description": "Additive OKLab lightness offset (-0.35 to 0.35). Positive = lighter/closer to white, negative = dimmer/deeper.",
					},
					"chroma_scale": map[string]interface{}{
						"type":        "number",
						"description": "Multiplicative OKLCH chroma change (-1.0 to 1.0, e.g. 0.5 = +50% vibrance, -0.3 = 30% softer) preserving lightness.",
					},
					"chroma_shift": map[string]interface{}{
						"type":        "number",
						"description": "Additive OKLCH chroma nudge (-0.12 to 0.12).",
					},
					"shift_a": map[string]interface{}{
						"type":        "number",
						"description": "OKLab green (-a) to red/ember (+a) chromatic shift (-0.15 to 0.15).",
					},
					"shift_b": map[string]interface{}{
						"type":        "number",
						"description": "OKLab blue/cool (-b) to yellow/amber (+b) chromatic shift (-0.15 to 0.15).",
					},
					"hue_shift": map[string]interface{}{
						"type":        "number",
						"description": "OKLCH hue rotation in degrees (-180 to 180).",
					},
					"toward_hex": map[string]interface{}{
						"type":        "string",
						"description": "Optional #rrggbb color to pull targeted colors toward in OKLab (e.g. '#ffffff' or '#cc432e').",
					},
					"toward_amount": map[string]interface{}{
						"type":        "number",
						"description": "Blend factor toward toward_hex (0 to 1).",
					},
					"surface_spread": map[string]interface{}{
						"type":        "number",
						"description": "Scale layer contrast between darker_background, dark_background, background, and lighter_background (-0.8 to 1.0).",
					},
					"bake": map[string]interface{}{
						"type":        "boolean",
						"description": "Commit the shift into the base palette and zero the sliders.",
					},
					"enforce_contrast": map[string]interface{}{
						"type":        "boolean",
						"description": "Auto-adjust lightness of unlocked failing keys to meet contrast rules.",
					},
					"min_fg_contrast": map[string]interface{}{
						"type":        "number",
						"description": "Minimum foreground contrast ratio when enforce_contrast is true (default 7.0).",
					},
					"min_ansi_contrast": map[string]interface{}{
						"type":        "number",
						"description": "Minimum accent/muted/ANSI contrast ratio when enforce_contrast is true (default 3.0).",
					},
				},
			},
		},
		{
			Name:        "reset_shifts",
			Description: "Reset non-destructive shifts for a single group or all groups, or reload the theme cleanly from disk.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"group": map[string]interface{}{
						"type":        "string",
						"description": "Group name to reset, or omit for all groups.",
					},
					"reload_from_disk": map[string]interface{}{
						"type":        "boolean",
						"description": "Discard unsaved edits and reload colors.toml from disk.",
					},
				},
			},
		},
		{
			Name:        "push_variants",
			Description: "Push named candidate palettes (e.g. W1, W2, +50% Creams) into the editor's live Variants strip so the user can click between them in the desktop preview and refine by dragging instead of viewing static HTMLs.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"variants": map[string]interface{}{
						"type": "array",
						"items": map[string]interface{}{
							"type": "object",
							"properties": map[string]interface{}{
								"name":        map[string]interface{}{"type": "string"},
								"description": map[string]interface{}{"type": "string"},
								"mode":        map[string]interface{}{"type": "string", "enum": []string{"light", "dark"}},
								"colors": map[string]interface{}{
									"type":                 "object",
									"additionalProperties": map[string]interface{}{"type": "string"},
									"description":          "Full or partial semantic key map; omitted keys inherit the current palette.",
								},
							},
							"required": []string{"name", "colors"},
						},
					},
					"select": map[string]interface{}{
						"type":        "string",
						"description": "Optional variant name to activate immediately.",
					},
					"replace": map[string]interface{}{
						"type":        "boolean",
						"description": "Replace existing non-Original variants instead of appending.",
					},
				},
				"required": []string{"variants"},
			},
		},
		{
			Name:        "select_variant",
			Description: "Switch the live editor to a named variant from the Variants strip (including 'Original').",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"name": map[string]interface{}{"type": "string"},
				},
				"required": []string{"name"},
			},
		},
		{
			Name:        "set_locked",
			Description: "Lock or unlock specific semantic color keys so group shifts and contrast fixes leave them untouched.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"locks": map[string]interface{}{
						"type":                 "object",
						"additionalProperties": map[string]interface{}{"type": "boolean"},
					},
				},
				"required": []string{"locks"},
			},
		},
		{
			Name:        "set_wallpaper",
			Description: "Change the wallpaper displayed behind the live Desktop Preview.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"path": map[string]interface{}{"type": "string"},
				},
				"required": []string{"path"},
			},
		},
		{
			Name:        "audit_palette",
			Description: "Audit contrast ratios against background, CIELAB dE76 separation, bluish channel dominance, foreground luminance %, and surface layer steps. Can audit the live editor or any theme on disk, and optionally fix contrast failures.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"theme": map[string]interface{}{
						"type":        "string",
						"description": "Optional theme name or path to audit headlessly without mutating the editor.",
					},
					"min_de": map[string]interface{}{
						"type":        "number",
						"description": "Minimum CIELAB dE76 separation (default 10).",
					},
					"min_fg_contrast": map[string]interface{}{
						"type":        "number",
						"description": "Minimum foreground contrast ratio (default 7.0).",
					},
					"min_ansi_contrast": map[string]interface{}{
						"type":        "number",
						"description": "Minimum accent/muted/ANSI contrast ratio (default 3.0).",
					},
					"fix": map[string]interface{}{
						"type":        "boolean",
						"description": "Auto-fix unlocked low-contrast keys in the live editor.",
					},
				},
			},
		},
		{
			Name:        "list_override_apps",
			Description: "List the apps that take per-theme color overrides (kitty, neovim, btop, ...), the file each writes into the theme folder, and the colors.toml keys each app's Omarchy template reads.",
			InputSchema: map[string]interface{}{"type": "object", "properties": map[string]interface{}{}},
		},
		{
			Name:        "set_app_overrides",
			Description: "Override palette colors for one app only, e.g. a darker background in kitty. Keys are colors.toml names. An empty string removes that override. save_theme renders the app's file into the theme folder with Omarchy's own template. Apps listed in get_state.handWrittenApps ship their own file and cannot be overridden.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"app": map[string]interface{}{"type": "string", "description": "App id from list_override_apps."},
					"colors": map[string]interface{}{
						"type":                 "object",
						"description":          "Map of colors.toml key to hex, or \"\" to remove.",
						"additionalProperties": map[string]interface{}{"type": "string"},
					},
					"clear": map[string]interface{}{"type": "boolean", "description": "Drop this app's existing overrides before applying colors."},
				},
				"required": []string{"app"},
			},
		},
		{
			Name:        "extract_from_wallpaper",
			Description: "Build a full palette from a wallpaper with one extraction style and add it to the variants bar as a new selected variant. Nothing is saved.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"path": map[string]interface{}{"type": "string", "description": "Image path. Defaults to the editor's active wallpaper."},
					"mode": map[string]interface{}{
						"type":        "string",
						"description": "Extraction style (default normal).",
						"enum":        []string{"normal", "muted", "pastel", "material", "bright", "colorful", "monochromatic", "analogous", "complementary", "split-complementary", "triadic", "tetradic", "earthtone", "forest", "ocean", "sunset", "fire", "midnight", "aurora", "neon", "vaporwave", "high-contrast", "duotone"},
					},
					"light": map[string]interface{}{"type": "boolean", "description": "Build a light palette. Defaults to the editor's current mode."},
					"name":  map[string]interface{}{"type": "string", "description": "Variant name (default \"Wall · <mode>\")."},
				},
			},
		},
		{
			Name:        "save_theme",
			Description: "Surgically write the current editor palette back to colors.toml (preserving comments, key ordering, and native keys), and render any app overrides into their app files. Hand-written app files are never touched. Optionally archive the prior colors.toml and re-apply to Omarchy without cycling the wallpaper.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"path": map[string]interface{}{
						"type":        "string",
						"description": "Optional explicit colors.toml or theme dir path (defaults to the currently open theme).",
					},
					"archive_backup": map[string]interface{}{
						"type":        "boolean",
						"description": "Copy the previous colors.toml to archive/palettes/ before overwriting.",
					},
					"apply": map[string]interface{}{
						"type":        "boolean",
						"description": "Apply the saved theme to the Omarchy desktop keeping the current wallpaper.",
					},
				},
			},
		},
		{
			Name:        "apply_preview",
			Description: "Temporarily apply the current editor palette to the live Omarchy desktop without editing the theme repo's colors.toml, or revert back to the prior theme.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"revert": map[string]interface{}{
						"type":        "boolean",
						"description": "Revert the desktop back to the previous non-Aether Omarchy theme.",
					},
				},
			},
		},
	}
}
