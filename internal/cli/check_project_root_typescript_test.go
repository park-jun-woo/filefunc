//ff:func feature=cli type=util control=sequence
//ff:what test: TestCheckProjectRootTypeScript
package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCheckProjectRootTypeScript(t *testing.T) {
	if err := CheckProjectRootTypeScript("/nonexistent/path"); err == nil {
		t.Error("expected error for nonexistent path")
	}

	tmp := t.TempDir()
	notDir := filepath.Join(tmp, "afile")
	os.WriteFile(notDir, []byte("x"), 0644)
	if err := CheckProjectRootTypeScript(notDir); err == nil {
		t.Error("expected error for non-directory path")
	}

	if err := CheckProjectRootTypeScript(tmp); err == nil {
		t.Error("expected error for missing tsconfig.json")
	}

	os.WriteFile(filepath.Join(tmp, "tsconfig.json"), []byte("{}"), 0644)
	if err := CheckProjectRootTypeScript(tmp); err == nil {
		t.Error("expected error for missing codebook.yaml")
	}

	os.WriteFile(filepath.Join(tmp, "codebook.yaml"), []byte(""), 0644)
	if err := CheckProjectRootTypeScript(tmp); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}
