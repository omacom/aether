package main

import (
	"embed"
	"fmt"
	"os"
	"runtime"
	"strings"

	"aether/cli"
	aetherevents "aether/internal/events"
	"aether/internal/omarchy"
	"aether/internal/platform"
	"aether/ipc"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed all:frontend/dist
var assets embed.FS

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
	app.focusTab = focusTab
	app.support = support

	if err := runGUI(app); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

// runGUI opens the window and blocks until the application quits.
func runGUI(app *App) error {
	wails := application.New(application.Options{
		Name:     "Aether",
		Services: []application.Service{application.NewService(app)},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Linux: application.LinuxOptions{
			// WebKit names its data folder after this. Lowercase is the folder
			// that Aether 5.1 and earlier used.
			ProgramName: "aether",
			// GTK4 uses this ID as the window's Wayland app_id. Keep it equal
			// to StartupWMClass in the .desktop files.
			ApplicationID: "li.oever.aether",
		},
	})
	aetherevents.SetEmitter(func(name string, payload any) {
		wails.Event.Emit(name, payload)
	})

	window := wails.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  "Aether",
		URL:    startURL(),
		Width:  900,
		Height: 700,
		// The frontend shows the window when its first screen is ready.
		Hidden:           true,
		BackgroundColour: application.NewRGB(30, 30, 46),
		// Delivers absolute paths for files dropped on an element with the
		// data-file-drop-target attribute. index.html sets it on the body.
		EnableFileDrop: true,
		Linux: application.LinuxWindow{
			WebviewGpuPolicy: application.WebviewGpuPolicyNever,
		},
	})
	window.OnWindowEvent(events.Common.WindowFilesDropped, func(e *application.WindowEvent) {
		aetherevents.Emit("files-dropped", e.Context().DroppedFiles())
	})

	return wails.Run()
}

// startURL keeps the page on the origin that Aether 5.1 and earlier used. The
// saved looks, GitHub repos and apply history are in localStorage, which WebKit
// stores for each origin. Wails 3 uses wails://localhost by default. The dev
// server needs that default, because Wails adds its port.
func startURL() string {
	if os.Getenv("FRONTEND_DEVSERVER_URL") != "" {
		return ""
	}
	return "wails://wails/"
}
