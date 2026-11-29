package template

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"aether/internal/platform"
)

// customAppConfig represents the config.json structure inside a custom app folder.
type customAppConfig struct {
	Template    string `json:"template"`
	Destination string `json:"destination"`
}

// CustomApp is a custom app folder that rendered and linked with no error.
type CustomApp struct {
	Name     string // folder name
	HookPath string // <folder>/post-apply.sh, empty when the file does not exist
}

// postApplyTimeout is the time limit of one post-apply.sh script.
const postApplyTimeout = 60 * time.Second

// RenderCustomApps scans ~/.config/aether/custom/ for app folders, renders each
// template with variable substitution, writes the output to outputDir and
// creates the destination symlinks. It starts no script. It returns the apps
// that succeeded, in folder order, and the joined errors of the others.
//
// Directory structure expected:
//
//	~/.config/aether/custom/
//	  cava/
//	    config.json      -> {"template": "theme.ini", "destination": "~/.config/cava/themes/aether"}
//	    theme.ini        -> Template file with {color} variables
//	    post-apply.sh    -> Optional script to run after apply
func RenderCustomApps(outputDir string, variables map[string]string) ([]CustomApp, error) {
	customDir := platform.CustomDir()

	entries, err := os.ReadDir(customDir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var apps []CustomApp
	var errs []error
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		appName := entry.Name()
		appPath := filepath.Join(customDir, appName)

		rendered, err := renderCustomApp(appPath, appName, outputDir, variables)
		if err != nil {
			errs = append(errs, fmt.Errorf("custom app %q: %w", appName, err))
			continue
		}
		if rendered {
			app := CustomApp{Name: appName}
			hook := filepath.Join(appPath, "post-apply.sh")
			if platform.FileExists(hook) {
				app.HookPath = hook
			}
			apps = append(apps, app)
		}
	}

	return apps, errors.Join(errs...)
}

// StartPostApplyHooks starts `bash <HookPath>` for each app that has a hook.
// It does not wait for the scripts. Each script has a time limit. It returns
// the joined start errors.
func StartPostApplyHooks(apps []CustomApp) error {
	var errs []error
	for _, app := range apps {
		if app.HookPath == "" {
			continue
		}
		if err := platform.RunAsyncWithTimeout(postApplyTimeout, "bash", app.HookPath); err != nil {
			errs = append(errs, fmt.Errorf("custom app %q: start post-apply.sh: %w", app.Name, err))
			continue
		}
		log.Printf("[%s] Executed post-apply.sh", app.Name)
	}
	return errors.Join(errs...)
}

// renderCustomApp handles a single custom app directory: reads config.json,
// processes the template, writes output and creates the symlink. It reports
// whether the app rendered. A folder with no config.json is skipped.
func renderCustomApp(appPath, appName, outputDir string, variables map[string]string) (bool, error) {
	// Read config.json
	configPath := filepath.Join(appPath, "config.json")
	data, err := os.ReadFile(configPath)
	if os.IsNotExist(err) {
		log.Printf("[%s] Missing config.json, skipping", appName)
		return false, nil
	}
	if err != nil {
		return false, err
	}

	var config customAppConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return false, err
	}

	if config.Template == "" {
		return false, fmt.Errorf("config.json missing 'template' field")
	}

	// Read and process the template
	templatePath := filepath.Join(appPath, config.Template)
	content, err := platform.ReadText(templatePath)
	if err != nil {
		return false, err
	}

	processed := ProcessTemplate(content, variables)

	// Write processed output to the output directory
	outputFileName := appName + "-" + config.Template
	outputPath, err := filepath.Abs(filepath.Join(outputDir, outputFileName))
	if err != nil {
		return false, err
	}
	if err := platform.EnsureDir(filepath.Dir(outputPath)); err != nil {
		return false, err
	}
	if err := platform.WriteText(outputPath, processed); err != nil {
		return false, err
	}
	log.Printf("[%s] Processed template: %s", appName, config.Template)

	// Create destination symlink if configured
	if config.Destination != "" {
		destPath := expandHome(config.Destination)
		if err := platform.CreateSymlink(outputPath, destPath); err != nil {
			return false, fmt.Errorf("install symlink at %s: %w", destPath, err)
		}
		log.Printf("[%s] Symlinked -> %s", appName, destPath)
	}

	return true, nil
}

// ReadCustomOverride checks if a custom override template exists for the given
// file name in ~/.config/aether/custom/. If found, returns its content and true.
// If not found, returns empty string and false.
func ReadCustomOverride(fileName string) (string, bool) {
	customPath := filepath.Join(platform.CustomDir(), fileName)
	if !platform.FileExists(customPath) {
		return "", false
	}
	content, err := platform.ReadText(customPath)
	if err != nil {
		log.Printf("Error reading custom override %s: %v", fileName, err)
		return "", false
	}
	log.Printf("Using custom override for %s", fileName)
	return content, true
}

// expandHome replaces a leading "~/" with the user's home directory.
func expandHome(path string) string {
	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return path
		}
		return filepath.Join(home, path[2:])
	}
	return path
}
