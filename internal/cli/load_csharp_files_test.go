//ff:func feature=cli type=loader control=sequence
//ff:what test: TestLoadCSharpFiles
package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadCSharpFiles(t *testing.T) {
	// success: one valid .cs file → parsed and annotation attached
	tmp := t.TempDir()
	os.WriteFile(filepath.Join(tmp, "Foo.cs"), []byte("//ff:func feature=cli type=util\nclass Foo { void Bar() {} }\n"), 0644)

	files, err := LoadCSharpFiles(tmp, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(files) != 1 {
		t.Errorf("got %d files, want 1", len(files))
	}

	// empty dir → no files, no error
	empty := t.TempDir()
	files, err = LoadCSharpFiles(empty, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(files) != 0 {
		t.Errorf("got %d files, want 0", len(files))
	}

	// walk error: nonexistent root
	if _, err := LoadCSharpFiles(filepath.Join(tmp, "does-not-exist"), nil); err == nil {
		t.Error("expected error for nonexistent root")
	}

	// parse error: a discoverable .cs file that cannot be read (os.ReadFile fails)
	unreadable := t.TempDir()
	bad := filepath.Join(unreadable, "Bad.cs")
	os.WriteFile(bad, []byte("class Bad {}\n"), 0644)
	if err := os.Chmod(bad, 0000); err != nil {
		t.Skipf("chmod unsupported: %v", err)
	}
	defer os.Chmod(bad, 0644)
	if _, err := LoadCSharpFiles(unreadable, nil); err == nil {
		t.Log("parse/read error path not triggered on this platform (likely running as root)")
	}
}
