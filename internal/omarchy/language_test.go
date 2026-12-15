package omarchy

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadLanguage(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}

	cases := []struct {
		name string
		path string
		want string
	}{
		{"missing file", filepath.Join(dir, "missing"), "en"},
		{"empty path", "", "en"},
		{"empty file", write("empty", ""), "en"},
		{"simple code", write("da", "da\n"), "da"},
		{"regional code", write("ptbr", "pt-BR\n"), "pt-BR"},
		{"three letters", write("fil", "fil"), "fil"},
		{"surrounding space", write("space", "  zh-CN  \nextra\n"), "zh-CN"},
		{"invalid code", write("bad", "../../etc/passwd\n"), "en"},
		{"upper case base", write("upper", "DA\n"), "en"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ReadLanguage(tc.path); got != tc.want {
				t.Fatalf("ReadLanguage() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestLanguageFile(t *testing.T) {
	t.Setenv("OMARCHY_LANGUAGE_FILE", "")
	t.Setenv("XDG_CONFIG_HOME", "/tmp/config")
	if got := LanguageFile(); got != "/tmp/config/omarchy/language" {
		t.Fatalf("LanguageFile() = %q", got)
	}

	t.Setenv("OMARCHY_LANGUAGE_FILE", "/tmp/other")
	if got := LanguageFile(); got != "/tmp/other" {
		t.Fatalf("LanguageFile() with override = %q", got)
	}
}
