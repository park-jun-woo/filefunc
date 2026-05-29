//ff:func feature=cli type=util control=sequence
//ff:what test: TestResolveLang
package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveLang(t *testing.T) {
	// explicit flag value wins, no detection needed
	if got, err := ResolveLang("python", "/nonexistent"); err != nil || got != "python" {
		t.Errorf("explicit = (%q, %v), want python", got, err)
	}

	// empty flag → auto-detect from go.mod marker
	goDir := t.TempDir()
	os.WriteFile(filepath.Join(goDir, "go.mod"), []byte("module m\n"), 0644)
	if got, err := ResolveLang("", goDir); err != nil || got != "go" {
		t.Errorf("autodetect = (%q, %v), want go", got, err)
	}

	// empty flag, no markers → error
	if _, err := ResolveLang("", t.TempDir()); err == nil {
		t.Error("expected error when language cannot be detected")
	}
}
