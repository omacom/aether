package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"runtime"

	"aether/internal/mcp"
	"aether/internal/omarchy"
	"aether/internal/platform"
	"aether/ipc"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	wailslinux "github.com/wailsapp/wails/v2/pkg/options/linux"
)

//go:embed all:frontend/dist
var assets embed.FS

var Version = "dev"

func printUsage() {
	fmt.Println(`Aether — Omarchy Theme Palette Editor & MCP Server

Usage:
  aether                        Launch the palette editor GUI
  aether --theme <name|path>    Open an Omarchy theme name, folder, or colors.toml
  aether mcp                    Run the stdio MCP server
  aether --version              Show version
  aether --help                 Show this help`)
}

func parseArgs(args []string) (cmd string, themeArg string) {
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "mcp":
			return "mcp", ""
		case "--help", "-h":
			return "help", ""
		case "--version", "-v":
			return "version", ""
		case "--theme", "-t":
			if i+1 < len(args) {
				themeArg = args[i+1]
				i++
			}
		}
	}
	return "gui", themeArg
}

func main() {
	cmd, themeArg := parseArgs(os.Args[1:])

	switch cmd {
	case "help":
		printUsage()
		return
	case "version":
		fmt.Printf("aether %s\n", Version)
		return
	case "mcp":
		srv := mcp.NewServer(Version)
		if err := srv.Serve(os.Stdin, os.Stdout); err != nil {
			fmt.Fprintf(os.Stderr, "mcp error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	support := omarchy.CheckSupport()

	if ipc.IsRunning() {
		if themeArg != "" {
			params, _ := json.Marshal(map[string]string{"theme": themeArg})
			resp, err := ipc.Send(ipc.DefaultSocketPath(), ipc.Request{Cmd: "open_theme", Params: params})
			if err != nil || !resp.OK {
				msg := ""
				if err != nil {
					msg = err.Error()
				} else {
					msg = resp.Error
				}
				fmt.Fprintf(os.Stderr, "failed to open theme in running Aether: %s\n", msg)
				os.Exit(1)
			}
			return
		}
		fmt.Fprintln(os.Stderr, "Aether is already running.")
		os.Exit(1)
	}

	if runtime.GOOS == "linux" && platform.IsNvidiaWayland() {
		if os.Getenv("WEBKIT_DISABLE_COMPOSITING_MODE") == "" {
			_ = os.Setenv("WEBKIT_DISABLE_COMPOSITING_MODE", "1")
		}
	}

	var app *App
	if support.Supported() {
		app = NewApp()
	} else {
		app = newBlockedApp(support)
	}
	defer app.CloseIPC()
	app.initialTheme = themeArg
	app.support = support

	err := wails.Run(&options.App{
		Title:       "Aether Editor",
		Width:       1240,
		Height:      800,
		MinWidth:    920,
		MinHeight:   640,
		StartHidden: true,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 30, G: 30, B: 46, A: 1},
		OnStartup:        app.startup,
		Bind: []interface{}{
			app,
		},
		Linux: &wailslinux.Options{
			ProgramName:      "Aether",
			WebviewGpuPolicy: wailslinux.WebviewGpuPolicyNever,
		},
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err.Error())
		os.Exit(1)
	}
}
