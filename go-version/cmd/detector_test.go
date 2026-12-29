package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDetectViteProjectPackageErrors(t *testing.T) {
	t.Run("missing", func(t *testing.T) {
		got := detectViteProject(t.TempDir())
		if got.ErrorMessage != "package.json not found in project" {
			t.Errorf("unexpected missing file error: %q", got.ErrorMessage)
		}
	})

	t.Run("malformed", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte("{bad"), 0o600); err != nil {
			t.Fatal(err)
		}
		got := detectViteProject(dir)
		if !strings.Contains(got.ErrorMessage, "parse package.json") || !strings.Contains(got.ErrorMessage, "invalid character") {
			t.Errorf("expected a package.json parse error with the JSON diagnostic, got %q", got.ErrorMessage)
		}
	})

	t.Run("read error", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.Mkdir(filepath.Join(dir, "package.json"), 0o700); err != nil {
			t.Fatal(err)
		}
		got := detectViteProject(dir)
		if !strings.Contains(got.ErrorMessage, "read package.json") {
			t.Errorf("expected a package.json read error, got %q", got.ErrorMessage)
		}
	})
}
