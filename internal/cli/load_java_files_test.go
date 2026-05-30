//ff:func feature=cli type=loader control=sequence
//ff:what test: TestLoadJavaFiles
package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadJavaFiles(t *testing.T) {
	// success: a real .java file parsed in-process via tree-sitter
	tmp := t.TempDir()
	os.WriteFile(filepath.Join(tmp, "Foo.java"), []byte("class Foo {\n  void bar() {}\n}\n"), 0644)

	files, err := LoadJavaFiles(tmp, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(files) != 1 {
		t.Errorf("got %d files, want 1", len(files))
	}

	// walk error: nonexistent root
	if _, err := LoadJavaFiles(filepath.Join(tmp, "does-not-exist"), nil); err == nil {
		t.Error("expected error for nonexistent root")
	}

	// parse error: a .java file that WalkFiles lists but cannot be read
	// (os.ReadFile inside ParseJavaFiles fails) → parsing error path
	if os.Geteuid() != 0 {
		bad := t.TempDir()
		p := filepath.Join(bad, "Bad.java")
		os.WriteFile(p, []byte("class Bad {}\n"), 0644)
		os.Chmod(p, 0000)
		defer os.Chmod(p, 0644)
		if _, err := LoadJavaFiles(bad, nil); err == nil {
			t.Error("expected parse error for unreadable java file")
		}
	}
}
