//ff:func feature=cli type=loader control=sequence
//ff:what test: TestLoadPythonFiles
package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadPythonFiles(t *testing.T) {
	// success: one valid .py file → parsed and annotation attached
	tmp := t.TempDir()
	os.WriteFile(filepath.Join(tmp, "mod.py"), []byte("# ff:func feature=cli type=util\ndef foo():\n    return 1\n"), 0644)

	files, err := LoadPythonFiles(tmp, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(files) != 1 {
		t.Errorf("got %d files, want 1", len(files))
	}

	// parse error: a .py file with invalid syntax → ParsePythonFiles fails
	bad := t.TempDir()
	os.WriteFile(filepath.Join(bad, "broken.py"), []byte("def (:\n"), 0644)
	if _, err := LoadPythonFiles(bad, nil); err == nil {
		t.Error("expected error for unparseable python file")
	}

	// walk error: nonexistent root
	if _, err := LoadPythonFiles(filepath.Join(tmp, "does-not-exist"), nil); err == nil {
		t.Error("expected error for nonexistent root")
	}
}
