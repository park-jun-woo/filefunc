//ff:func feature=cli type=util control=sequence
//ff:what test: TestBuildGraph
package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBuildGraph(t *testing.T) {
	if _, _, err := BuildGraph("/nonexistent/path"); err == nil {
		t.Error("expected error for missing go.mod")
	}

	tmp := t.TempDir()
	os.WriteFile(filepath.Join(tmp, "go.mod"), []byte("module testmod\n\ngo 1.18\n"), 0644)
	os.WriteFile(filepath.Join(tmp, "main.go"), []byte("package main\n\nfunc main() { helper() }\n\nfunc helper() {}\n"), 0644)
	os.WriteFile(filepath.Join(tmp, "broken.go"), []byte("package main\n\nfunc {{{ broken\n"), 0644)

	g, files, err := BuildGraph(tmp)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if g == nil {
		t.Fatal("expected non-nil call graph")
	}
	if len(files) == 0 {
		t.Error("expected at least one parsed file")
	}

	walkErr := t.TempDir()
	os.WriteFile(filepath.Join(walkErr, "go.mod"), []byte("module wm\n"), 0644)
	sub := filepath.Join(walkErr, "sub")
	os.Mkdir(sub, 0000)
	defer os.Chmod(sub, 0755)
	if _, _, err := BuildGraph(walkErr); err == nil {
		t.Log("walk error path not triggered on this platform")
	}
}
