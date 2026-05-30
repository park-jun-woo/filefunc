//ff:func feature=cli type=util control=sequence
//ff:what test: TestCheckProjectRootJava
package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCheckProjectRootJava(t *testing.T) {
	if err := CheckProjectRootJava("/nonexistent/path"); err == nil {
		t.Error("expected error for nonexistent path")
	}

	tmp := t.TempDir()
	notDir := filepath.Join(tmp, "afile")
	os.WriteFile(notDir, []byte("x"), 0644)
	if err := CheckProjectRootJava(notDir); err == nil {
		t.Error("expected error for non-directory path")
	}

	if err := CheckProjectRootJava(tmp); err == nil {
		t.Error("expected error for missing build file")
	}

	os.WriteFile(filepath.Join(tmp, "pom.xml"), []byte(""), 0644)
	if err := CheckProjectRootJava(tmp); err == nil {
		t.Error("expected error for missing codebook.yaml")
	}

	os.WriteFile(filepath.Join(tmp, "codebook.yaml"), []byte(""), 0644)
	if err := CheckProjectRootJava(tmp); err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	// build.gradle variant satisfies the build-marker check
	gradle := t.TempDir()
	os.WriteFile(filepath.Join(gradle, "build.gradle"), []byte(""), 0644)
	os.WriteFile(filepath.Join(gradle, "codebook.yaml"), []byte(""), 0644)
	if err := CheckProjectRootJava(gradle); err != nil {
		t.Errorf("unexpected error for gradle project: %v", err)
	}
}
