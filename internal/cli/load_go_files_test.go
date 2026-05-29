//ff:func feature=cli type=loader control=sequence
//ff:what test: TestLoadGoFiles
package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadGoFiles(t *testing.T) {
	// success + parse-error skip: one valid, one broken .go file
	tmp := t.TempDir()
	os.WriteFile(filepath.Join(tmp, "ok.go"), []byte("package main\n\nfunc main() {}\n"), 0644)
	os.WriteFile(filepath.Join(tmp, "broken.go"), []byte("package main\n\nfunc {{{ broken\n"), 0644)

	files, err := LoadGoFiles(tmp, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(files) != 1 {
		t.Errorf("got %d files, want 1 (broken skipped)", len(files))
	}

	// walk error: nonexistent root
	if _, err := LoadGoFiles(filepath.Join(tmp, "does-not-exist"), nil); err == nil {
		t.Error("expected error for nonexistent root")
	}
}
