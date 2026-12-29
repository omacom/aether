package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"aether/ipc"
)

// RunIPC dispatches bare subcommands to a running Aether instance via IPC.
// These commands require a running Aether GUI.
func RunIPC(args []string) int {
	jsonOut, args := stripJSON(args)
	if len(args) == 0 {
		return printError(jsonOut, "Usage: aether <command> [--json]")
	}

	cmd := args[0]
	rest := args[1:]

	req := ipc.Request{Cmd: cmd}

	switch cmd {
	case "extract":
		if len(rest) == 0 {
			return printError(jsonOut, "Usage: aether extract <wallpaper> [--mode X] [--light-mode]")
		}
		req.Path = expandHome(rest[0])
		modeProvided, _ := hasFlag(rest[1:], "--mode")
		mode, rest := parseFlag(rest[1:], "--mode")
		if modeProvided {
			if !validModes[mode] {
				return printError(jsonOut, "Invalid extraction mode: "+mode)
			}
			req.Mode = mode
		}
		lm, _ := hasFlag(rest, "--light-mode")
		if lm {
			req.LightMode = &lm
		}

	case "set-color":
		if len(rest) < 2 {
			return printError(jsonOut, "Usage: aether set-color <index> <hex>")
		}
		idx, err := strconv.Atoi(rest[0])
		if err != nil {
			return printError(jsonOut, "Invalid index: "+rest[0])
		}
		req.Index = idx
		value, err := parseHexArg(rest[1])
		if err != nil {
			return printError(jsonOut, err.Error())
		}
		req.Value = value

	case "set-palette":
		if len(rest) == 0 {
			return printError(jsonOut, "Usage: aether set-palette <json-array>")
		}
		var colors []string
		if err := json.Unmarshal([]byte(rest[0]), &colors); err != nil {
			return printError(jsonOut, "Invalid JSON palette: "+err.Error())
		}
		if err := parseHexList(colors); err != nil {
			return printError(jsonOut, err.Error())
		}
		req.Palette = colors

	case "adjust":
		provided := parseFlagNames(rest)
		adj, _ := parseAdjustmentFlags(rest)
		if provided["--vibrance"] {
			req.Vibrance = &adj.Vibrance
		}
		if provided["--saturation"] {
			req.Saturation = &adj.Saturation
		}
		if provided["--contrast"] {
			req.Contrast = &adj.Contrast
		}
		if provided["--brightness"] {
			req.Brightness = &adj.Brightness
		}
		if provided["--shadows"] {
			req.Shadows = &adj.Shadows
		}
		if provided["--highlights"] {
			req.Highlights = &adj.Highlights
		}
		if provided["--hue-shift"] {
			req.HueShift = &adj.HueShift
		}
		if provided["--temperature"] {
			req.Temperature = &adj.Temperature
		}
		if provided["--tint"] {
			req.Tint = &adj.Tint
		}
		if provided["--gamma"] {
			req.Gamma = &adj.Gamma
		}
		if provided["--black-point"] {
			req.BlackPoint = &adj.BlackPoint
		}
		if provided["--white-point"] {
			req.WhitePoint = &adj.WhitePoint
		}

	case "set-mode":
		if len(rest) == 0 {
			return printError(jsonOut, "Usage: aether set-mode <mode>")
		}
		if !validModes[rest[0]] {
			return printError(jsonOut, "Invalid extraction mode: "+rest[0])
		}
		req.Mode = rest[0]

	case "load-blueprint", "apply-blueprint":
		if len(rest) == 0 {
			return printError(jsonOut, "Usage: aether "+cmd+" <name>")
		}
		req.Name = rest[0]

	case "set-wallpaper":
		if len(rest) == 0 {
			return printError(jsonOut, "Usage: aether set-wallpaper <path>")
		}
		req.Path = expandHome(rest[0])

	case "status", "apply", "toggle-light-mode", "list-blueprints", "get-variables":
		// No extra args needed

	default:
		return printError(jsonOut, "Unknown IPC command: "+cmd)
	}

	if req.Path != "" {
		// The GUI may have a different working directory than the CLI caller.
		path, err := filepath.Abs(req.Path)
		if err != nil {
			return printError(jsonOut, "Failed to resolve wallpaper path: "+err.Error())
		}
		req.Path = path
	}

	resp, err := ipc.Send(ipc.DefaultSocketPath(), req)
	if err != nil {
		if jsonOut {
			return printErrorJSON(err.Error())
		}
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	if !jsonOut {
		for _, notice := range resp.Notices {
			fmt.Fprintln(os.Stderr, plainText(notice))
		}
	}

	if !resp.OK {
		if jsonOut {
			return printErrorJSON(resp.Error)
		}
		fmt.Fprintln(os.Stderr, "Error:", plainText(resp.Error))
		return 1
	}

	if jsonOut {
		return printJSON(resp)
	}

	// Human-readable output
	switch cmd {
	case "status":
		printStatus(resp)
	case "extract":
		printStatus(resp)
	case "set-color", "set-palette", "adjust":
		printStatus(resp)
	case "toggle-light-mode":
		if resp.LightMode != nil {
			fmt.Printf("Light mode: %v\n", *resp.LightMode)
		}
	case "load-blueprint":
		printStatus(resp)
	default:
		fmt.Println("OK")
	}
	return 0
}

func printStatus(resp ipc.Response) {
	if resp.Mode != "" {
		fmt.Printf("Mode: %s\n", resp.Mode)
	}
	if resp.LightMode != nil {
		fmt.Printf("Light mode: %v\n", *resp.LightMode)
	}
	if resp.Wallpaper != "" {
		fmt.Printf("Wallpaper: %s\n", plainName(resp.Wallpaper))
	}
	if len(resp.Palette) > 0 {
		fmt.Println("Palette:")
		for i, c := range resp.Palette {
			if i < 16 {
				fmt.Printf("  %2d %-16s %s\n", i, paletteNames[i], c)
			}
		}
	}
}
