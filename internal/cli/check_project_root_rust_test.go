//ff:func feature=cli type=util control=sequence
//ff:what test: TestCheckProjectRootRust
package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCheckProjectRootRust(t *testing.T) {
	if err := CheckProjectRootRust("/nonexistent/path"); err == nil {
		t.Error("expected error for nonexistent path")
	}

	tmp := t.TempDir()
	notDir := filepath.Join(tmp, "afile")
	os.WriteFile(notDir, []byte("x"), 0644)
	if err := CheckProjectRootRust(notDir); err == nil {
		t.Error("expected error for non-directory path")
	}

	if err := CheckProjectRootRust(tmp); err == nil {
		t.Error("expected error for missing Cargo.toml")
	}

	os.WriteFile(filepath.Join(tmp, "Cargo.toml"), []byte(""), 0644)
	if err := CheckProjectRootRust(tmp); err == nil {
		t.Error("expected error for missing codebook.yaml")
	}

	os.WriteFile(filepath.Join(tmp, "codebook.yaml"), []byte(""), 0644)
	if err := CheckProjectRootRust(tmp); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}
