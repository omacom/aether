package omarchy

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// DefaultLanguage is the language code Aether uses when Omarchy has no
// language file or the file holds no valid code.
const DefaultLanguage = "en"

var languageCode = regexp.MustCompile(`^[a-z]{2,3}(-[A-Za-z]{2})?$`)

// LanguageFile returns the file that holds the language picked under
// Omarchy's Setup > Region > Language. OMARCHY_LANGUAGE_FILE overrides it,
// as it does for omarchy-language.
func LanguageFile() string {
	if path := os.Getenv("OMARCHY_LANGUAGE_FILE"); path != "" {
		return path
	}
	dir := os.Getenv("XDG_CONFIG_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		dir = filepath.Join(home, ".config")
	}
	return filepath.Join(dir, "omarchy", "language")
}

// ReadLanguage returns the language code on the first line of path. It
// returns DefaultLanguage when the file is missing or the code is not valid.
func ReadLanguage(path string) string {
	if path == "" {
		return DefaultLanguage
	}
	file, err := os.Open(path)
	if err != nil {
		return DefaultLanguage
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	if !scanner.Scan() {
		return DefaultLanguage
	}
	code := strings.TrimSpace(scanner.Text())
	if !languageCode.MatchString(code) {
		return DefaultLanguage
	}
	return code
}

// CurrentLanguage returns the Omarchy language code of this user.
func CurrentLanguage() string {
	return ReadLanguage(LanguageFile())
}
