//ff:func feature=cli type=loader control=sequence
//ff:what test: TestLoadRustFiles
package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadRustFiles(t *testing.T) {
	// success: a real .rs file parsed in-process via tree-sitter
	tmp := t.TempDir()
	os.WriteFile(filepath.Join(tmp, "foo.rs"), []byte("fn foo() {}\n"), 0644)

	files, err := LoadRustFiles(tmp, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(files) != 1 {
		t.Errorf("got %d files, want 1", len(files))
	}

	// walk error: nonexistent root
	if _, err := LoadRustFiles(filepath.Join(tmp, "does-not-exist"), nil); err == nil {
		t.Error("expected error for nonexistent root")
	}

	// parse error: a .rs file that WalkFiles lists but cannot be read
	// (os.ReadFile inside ParseRustFiles fails) → parsing error path
	if os.Geteuid() != 0 {
		bad := t.TempDir()
		p := filepath.Join(bad, "bad.rs")
		os.WriteFile(p, []byte("fn bad() {}\n"), 0644)
		os.Chmod(p, 0000)
		defer os.Chmod(p, 0644)
		if _, err := LoadRustFiles(bad, nil); err == nil {
			t.Error("expected parse error for unreadable rust file")
		}
	}
}
