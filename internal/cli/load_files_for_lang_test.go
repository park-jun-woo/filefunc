//ff:func feature=cli type=loader control=sequence
//ff:what test: TestLoadFilesForLang
package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadFilesForLang(t *testing.T) {
	// go branch: temp project with a go file
	goDir := t.TempDir()
	os.WriteFile(filepath.Join(goDir, "x.go"), []byte("package main\n\nfunc main() {}\n"), 0644)
	if _, err := LoadFilesForLang(goDir, "go", nil); err != nil {
		t.Errorf("go: unexpected error %v", err)
	}

	// python branch: empty dir (no .py files → no runtime invoked)
	if _, err := LoadFilesForLang(t.TempDir(), "python", nil); err != nil {
		t.Errorf("python: unexpected error %v", err)
	}

	// typescript branch: empty dir (no .ts files → no runtime invoked)
	if _, err := LoadFilesForLang(t.TempDir(), "typescript", nil); err != nil {
		t.Errorf("typescript: unexpected error %v", err)
	}

	// csharp branch: empty dir (no .cs files)
	if _, err := LoadFilesForLang(t.TempDir(), "csharp", nil); err != nil {
		t.Errorf("csharp: unexpected error %v", err)
	}

	// java branch: empty dir (no .java files)
	if _, err := LoadFilesForLang(t.TempDir(), "java", nil); err != nil {
		t.Errorf("java: unexpected error %v", err)
	}

	// rust branch: empty dir (no .rs files)
	if _, err := LoadFilesForLang(t.TempDir(), "rust", nil); err != nil {
		t.Errorf("rust: unexpected error %v", err)
	}

	// default branch: unsupported language → error
	if _, err := LoadFilesForLang(t.TempDir(), "ruby", nil); err == nil {
		t.Error("expected error for unsupported language")
	}
}
