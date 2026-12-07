package main

import (
	"embed"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"aether/cli"
	"aether/internal/omarchy"
	"aether/internal/platform"
	"aether/internal/theme"
	"aether/ipc"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	wailslinux "github.com/wailsapp/wails/v2/pkg/options/linux"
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
// command. GUI flags such as --tab and --open are not CLI commands.
func isCLIArgs(args []string) bool {
	if len(args) == 0 {
		return false
	}
	first := args[0]
	if strings.HasPrefix(first, "--") {
		return first != "--tab" && !strings.HasPrefix(first, "--tab=") &&
			first != "--open" && !strings.HasPrefix(first, "--open=")
	}
	return ipcCommands[first] || first == "upgrade"
}

type guiLaunchOptions struct {
	focusTab     string
	initialImage string
}

func resolveOpenImagePath(raw string) (string, error) {
	p := strings.TrimSpace(raw)
	if p == "" {
		return "", fmt.Errorf("image path is required")
	}
	if strings.HasPrefix(p, "file://") {
		u, err := url.Parse(p)
		if err != nil {
			return "", fmt.Errorf("invalid file URI %q: %w", raw, err)
		}
		if u.Host != "" && u.Host != "localhost" {
			return "", fmt.Errorf("remote file URI is not supported: %q", raw)
		}
		p = u.Path
	}
	if strings.HasPrefix(p, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("resolve home directory: %w", err)
		}
		p = filepath.Join(home, p[2:])
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", fmt.Errorf("resolve image path %q: %w", raw, err)
	}
	info, err := os.Stat(abs)
	if err != nil {
		return "", fmt.Errorf("open image %q: %w", abs, err)
	}
	if info.IsDir() {
		return "", fmt.Errorf("expected an image file, got directory: %s", abs)
	}
	if !theme.IsImageFile(abs) {
		return "", fmt.Errorf("unsupported image file: %s", abs)
	}
	return abs, nil
}

func parseGUILaunchArgs(args []string) (guiLaunchOptions, error) {
	var opts guiLaunchOptions
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--tab":
			if i+1 >= len(args) {
				return opts, fmt.Errorf("--tab requires a tab name")
			}
			opts.focusTab = args[i+1]
			i++
		case strings.HasPrefix(arg, "--tab="):
			opts.focusTab = strings.TrimPrefix(arg, "--tab=")
		case arg == "--open":
			if i+1 >= len(args) {
				return opts, fmt.Errorf("--open requires an image path")
			}
			if opts.initialImage != "" {
				return opts, fmt.Errorf("multiple image paths provided")
			}
			resolved, err := resolveOpenImagePath(args[i+1])
			if err != nil {
				return opts, err
			}
			opts.initialImage = resolved
			i++
		case strings.HasPrefix(arg, "--open="):
			if opts.initialImage != "" {
				return opts, fmt.Errorf("multiple image paths provided")
			}
			resolved, err := resolveOpenImagePath(strings.TrimPrefix(arg, "--open="))
			if err != nil {
				return opts, err
			}
			opts.initialImage = resolved
		case strings.HasPrefix(arg, "-"):
			return opts, fmt.Errorf("unknown option: %s", arg)
		default:
			if opts.initialImage != "" {
				return opts, fmt.Errorf("unexpected extra argument: %s", arg)
			}
			resolved, err := resolveOpenImagePath(arg)
			if err != nil {
				return opts, err
			}
			opts.initialImage = resolved
		}
	}
	if opts.initialImage != "" && opts.focusTab == "" {
		opts.focusTab = "editor"
	}
	return opts, nil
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

	var launchOpts guiLaunchOptions
	if support.Supported() {
		var err error
		launchOpts, err = parseGUILaunchArgs(args)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	}

	if ipc.IsRunning() {
		if launchOpts.initialImage != "" {
			resp, err := ipc.Send(ipc.DefaultSocketPath(), ipc.Request{
				Cmd:  "open-image",
				Path: launchOpts.initialImage,
			})
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
			if !resp.OK {
				fmt.Fprintf(os.Stderr, "Error: %s\n", resp.Error)
				os.Exit(1)
			}
			os.Exit(0)
		}
		if resp, err := ipc.Send(ipc.DefaultSocketPath(), ipc.Request{Cmd: "focus"}); err == nil && resp.OK {
			os.Exit(0)
		}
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

	// GUI mode: launch Wails application
	var app *App
	if support.Supported() {
		app = NewApp()
	} else {
		app = newBlockedApp(support)
	}
	defer app.CloseIPC()
	app.focusTab = launchOpts.focusTab
	app.initialImage = launchOpts.initialImage
	app.support = support

	err := wails.Run(&options.App{
		Title:       "Aether",
		Width:       900,
		Height:      700,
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
