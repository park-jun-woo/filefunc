//ff:func feature=cli type=util control=sequence
//ff:what test: TestCheckProjectRootCSharp
package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCheckProjectRootCSharp(t *testing.T) {
	if err := CheckProjectRootCSharp("/nonexistent/path"); err == nil {
		t.Error("expected error for nonexistent path")
	}

	tmp := t.TempDir()
	notDir := filepath.Join(tmp, "afile")
	os.WriteFile(notDir, []byte("x"), 0644)
	if err := CheckProjectRootCSharp(notDir); err == nil {
		t.Error("expected error for non-directory path")
	}

	if err := CheckProjectRootCSharp(tmp); err == nil {
		t.Error("expected error for missing .csproj/.sln")
	}

	os.WriteFile(filepath.Join(tmp, "app.csproj"), []byte(""), 0644)
	if err := CheckProjectRootCSharp(tmp); err == nil {
		t.Error("expected error for missing codebook.yaml")
	}

	os.WriteFile(filepath.Join(tmp, "codebook.yaml"), []byte(""), 0644)
	if err := CheckProjectRootCSharp(tmp); err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	// .sln variant satisfies the build-marker check
	sln := t.TempDir()
	os.WriteFile(filepath.Join(sln, "app.sln"), []byte(""), 0644)
	os.WriteFile(filepath.Join(sln, "codebook.yaml"), []byte(""), 0644)
	if err := CheckProjectRootCSharp(sln); err != nil {
		t.Errorf("unexpected error for .sln project: %v", err)
	}
}
