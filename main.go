package main

import (
	"embed"
	"fmt"
	"os"
	"runtime"
	"strings"

	"aether/cli"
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

// maxWindowSize is larger than any monitor. When MaxWidth and MaxHeight are
// 0, Wails on Linux sets the max size to the monitor size that GTK reports at
// startup. The window then cannot grow past that size, and a tiling
// compositor leaves it smaller than its tile on a larger monitor.
const maxWindowSize = 32767

// ipcCommands are the bare subcommands that route to a running instance.
var ipcCommands = map[string]bool{
	"status": true, "extract": true, "set-color": true, "set-palette": true,
	"adjust": true, "set-mode": true, "apply": true, "toggle-light-mode": true,
	"load-blueprint": true, "apply-blueprint": true,
	"list-blueprints": true, "set-wallpaper": true, "get-variables": true,
}

// isCLIArgs reports whether args (without the program name) start a CLI
// command. A GUI flag such as --tab is not a CLI command.
func isCLIArgs(args []string) bool {
	if len(args) == 0 {
		return false
	}
	first := args[0]
	if strings.HasPrefix(first, "--") {
		return first != "--tab"
	}
	return ipcCommands[first] || first == "upgrade"
}

func main() {
	args := os.Args[1:]

	// Help and version read no system state. They run on every system.
	if len(args) > 0 && cli.IsMetaCommand(args[0]) {
		os.Exit(cli.Run(args, EmbeddedTemplates))
	}

	// Each other command needs a supported Omarchy.
	support := omarchy.CheckSupport()

	if isCLIArgs(args) {
		if !support.Supported() {
			cli.PrintSupportMessage(os.Stderr, support)
			os.Exit(1)
		}
		if ipcCommands[args[0]] {
			os.Exit(cli.RunIPC(args))
		}
		os.Exit(cli.Run(args, EmbeddedTemplates))
	}

	if ipc.IsRunning() {
		fmt.Fprintln(os.Stderr, "Aether is already running. Use IPC commands to control it.")
		os.Exit(1)
	}

	// Work around WebKitGTK + NVIDIA Wayland protocol error (Protocol error 71).
	// NVIDIA's DMA-BUF/drm_syncobj implementation can crash WebKitGTK's
	// compositor on Wayland. Disabling compositing mode prevents the crash.
	if runtime.GOOS == "linux" && platform.IsNvidiaWayland() {
		if os.Getenv("WEBKIT_DISABLE_COMPOSITING_MODE") == "" {
			os.Setenv("WEBKIT_DISABLE_COMPOSITING_MODE", "1")
		}
	}

	// Parse GUI-specific flags
	focusTab := ""
	for i := 1; i < len(os.Args); i++ {
		if os.Args[i] == "--tab" && i+1 < len(os.Args) {
			focusTab = os.Args[i+1]
			i++
		}
	}

	// GUI mode: launch Wails application
	var app *App
	if support.Supported() {
		app = NewApp()
	} else {
		app = newBlockedApp(support)
	}
	defer app.CloseIPC()
	app.focusTab = focusTab
	app.support = support

	err := wails.Run(&options.App{
		Title:       "Aether",
		Width:       900,
		Height:      700,
		MaxWidth:    maxWindowSize,
		MaxHeight:   maxWindowSize,
		StartHidden: true,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 30, G: 30, B: 46, A: 1},
		OnStartup:        app.startup,
		// EnableFileDrop delivers absolute paths for files dropped on the
		// window. Do not set DisableWebViewDrop on Linux: Wails needs the
		// webview's GTK drag destination to receive the paths. The frontend
		// calls preventDefault so WebKit does not navigate to the file.
		DragAndDrop: &options.DragAndDrop{
			EnableFileDrop: true,
		},
		Bind: []interface{}{
			app,
		},
		Linux: &wailslinux.Options{
			ProgramName: "Aether",
			// A non-nil Linux options struct bypasses Wails' GPU-safe default.
			WebviewGpuPolicy: wailslinux.WebviewGpuPolicyNever,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
