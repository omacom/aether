package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"syscall"

	"aether/internal/blueprint"
)

func runShowBlueprint(args []string) int {
	jsonOut, args := stripJSON(args)
	if len(args) == 0 {
		msg := "Usage: aether --show-blueprint <name>"
		if jsonOut {
			return printErrorJSON(msg)
		}
		fmt.Fprintln(os.Stderr, msg)
		return 1
	}

	name := args[0]
	svc := blueprint.NewService()
	bp, err := svc.FindByName(name)
	if err != nil {
		msg := fmt.Sprintf("Error: %v", err)
		if jsonOut {
			return printErrorJSON(msg)
		}
		fmt.Fprintln(os.Stderr, plainText(msg))
		return 1
	}
	if bp == nil {
		msg := fmt.Sprintf("Blueprint %q not found", name)
		if jsonOut {
			return printErrorJSON(msg)
		}
		fmt.Fprintln(os.Stderr, msg)
		return 1
	}

	if jsonOut {
		return printJSON(bp)
	}

	fmt.Printf("Blueprint: %s\n", plainName(bp.Name))
	fmt.Printf("  Timestamp: %d\n", bp.Timestamp)
	fmt.Printf("  Light mode: %v\n", bp.Palette.LightMode)
	if bp.Palette.Wallpaper != "" {
		fmt.Printf("  Wallpaper: %s\n", plainName(bp.Palette.Wallpaper))
	}
	if bp.Palette.WallpaperURL != "" {
		fmt.Printf("  Wallpaper URL: %s\n", plainName(bp.Palette.WallpaperURL))
	}
	fmt.Println("  Colors:")
	for i, c := range bp.Palette.Colors {
		if i < 16 {
			fmt.Printf("    %2d %-16s %s\n", i, paletteNames[i], c)
		}
	}
	if len(bp.AppOverrides) > 0 {
		fmt.Printf("  App overrides: %d app(s)\n", len(bp.AppOverrides))
		for app := range bp.AppOverrides {
			fmt.Printf("    - %s\n", plainName(app))
		}
	}
	return 0
}

func runDeleteBlueprint(args []string) int {
	jsonOut, args := stripJSON(args)
	if len(args) == 0 {
		msg := "Usage: aether --delete-blueprint <name>"
		if jsonOut {
			return printErrorJSON(msg)
		}
		fmt.Fprintln(os.Stderr, msg)
		return 1
	}

	name := args[0]
	svc := blueprint.NewService()

	if err := svc.Delete(name); err != nil {
		msg := fmt.Sprintf("Failed to delete: %v", err)
		if jsonOut {
			return printErrorJSON(msg)
		}
		fmt.Fprintln(os.Stderr, "Error:", plainText(msg))
		return 1
	}

	if jsonOut {
		return printJSON(map[string]interface{}{
			"deleted": name,
			"ok":      true,
		})
	}
	fmt.Printf("Deleted blueprint: %s\n", plainName(name))
	return 0
}

// writeFileNoFollow is os.WriteFile with mode 0644, but it replaces a symlink
// at path and does not follow it. So a new file follows the umask, and an
// existing file keeps its mode and its write protection.
func writeFileNoFollow(path string, data []byte) error {
	const flags = os.O_WRONLY | os.O_CREATE | os.O_TRUNC | syscall.O_NOFOLLOW
	file, err := os.OpenFile(path, flags, 0o644)
	if errors.Is(err, syscall.ELOOP) {
		if err := os.Remove(path); err != nil {
			return err
		}
		file, err = os.OpenFile(path, flags|os.O_EXCL, 0o644)
	}
	if err != nil {
		return err
	}
	_, err = file.Write(data)
	return errors.Join(err, file.Close())
}

func runExportBlueprint(args []string) int {
	jsonOut, args := stripJSON(args)
	outputPath, args := parseFlag(args, "--output")

	if len(args) == 0 {
		msg := "Usage: aether --export-blueprint <name> [--output <path>]"
		if jsonOut {
			return printErrorJSON(msg)
		}
		fmt.Fprintln(os.Stderr, msg)
		return 1
	}

	name := args[0]
	svc := blueprint.NewService()
	bp, err := svc.FindByName(name)
	if err != nil {
		msg := fmt.Sprintf("Error: %v", err)
		if jsonOut {
			return printErrorJSON(msg)
		}
		fmt.Fprintln(os.Stderr, plainText(msg))
		return 1
	}
	if bp == nil {
		msg := fmt.Sprintf("Blueprint %q not found", name)
		if jsonOut {
			return printErrorJSON(msg)
		}
		fmt.Fprintln(os.Stderr, msg)
		return 1
	}

	data, err := json.MarshalIndent(bp, "", "  ")
	if err != nil {
		msg := fmt.Sprintf("Failed to marshal: %v", err)
		if jsonOut {
			return printErrorJSON(msg)
		}
		fmt.Fprintln(os.Stderr, "Error:", plainText(msg))
		return 1
	}

	if outputPath == "" {
		// The sender of a blueprint chooses its name. The default file is
		// always in the current folder, and never the target of a link there.
		outputPath = blueprint.ExportFileName(bp.Name)
		err = writeFileNoFollow(outputPath, data)
	} else {
		outputPath = expandHome(outputPath)
		err = os.WriteFile(outputPath, data, 0644)
	}
	if err != nil {
		msg := fmt.Sprintf("Failed to write: %v", err)
		if jsonOut {
			return printErrorJSON(msg)
		}
		fmt.Fprintln(os.Stderr, "Error:", plainText(msg))
		return 1
	}

	if jsonOut {
		return printJSON(map[string]interface{}{
			"exported": bp.Name,
			"path":     outputPath,
			"ok":       true,
		})
	}
	fmt.Printf("Exported blueprint %q to %s\n", bp.Name, plainName(outputPath))
	return 0
}
