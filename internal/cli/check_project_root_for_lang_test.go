//ff:func feature=cli type=util control=sequence
//ff:what test: TestCheckProjectRootForLang
package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCheckProjectRootForLang(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module test"), 0644)
	os.WriteFile(filepath.Join(dir, "codebook.yaml"), []byte(""), 0644)
	os.WriteFile(filepath.Join(dir, "tsconfig.json"), []byte("{}"), 0644)

	if err := CheckProjectRootForLang(dir, "go"); err != nil {
		t.Errorf("go dispatch error: %v", err)
	}
	if err := CheckProjectRootForLang(dir, "python"); err != nil {
		t.Errorf("python dispatch error: %v", err)
	}
	if err := CheckProjectRootForLang(dir, "typescript"); err != nil {
		t.Errorf("typescript dispatch error: %v", err)
	}
	if err := CheckProjectRootForLang(dir, "ruby"); err == nil {
		t.Error("expected error for unsupported language")
	}
}
