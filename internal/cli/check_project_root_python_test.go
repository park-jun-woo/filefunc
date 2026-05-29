//ff:func feature=cli type=util control=sequence
//ff:what test: TestCheckProjectRootPython
package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCheckProjectRootPython(t *testing.T) {
	if err := CheckProjectRootPython("/nonexistent/path"); err == nil {
		t.Error("expected error for nonexistent path")
	}

	tmp := t.TempDir()
	notDir := filepath.Join(tmp, "afile")
	os.WriteFile(notDir, []byte("x"), 0644)
	if err := CheckProjectRootPython(notDir); err == nil {
		t.Error("expected error for non-directory path")
	}

	if err := CheckProjectRootPython(tmp); err == nil {
		t.Error("expected error for missing codebook.yaml")
	}

	os.WriteFile(filepath.Join(tmp, "codebook.yaml"), []byte(""), 0644)
	if err := CheckProjectRootPython(tmp); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}
