//ff:func feature=cli type=util control=sequence
//ff:what test: TestBuildGraphForLang
package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBuildGraphForLang(t *testing.T) {
	tmp := t.TempDir()
	os.WriteFile(filepath.Join(tmp, "go.mod"), []byte("module testmod\n"), 0644)
	if _, _, err := BuildGraphForLang(tmp, "go"); err != nil {
		t.Errorf("go dispatch error: %v", err)
	}

	if _, _, err := BuildGraphForLang(t.TempDir(), "python"); err != nil {
		t.Errorf("python dispatch error: %v", err)
	}

	if _, _, err := BuildGraphForLang(t.TempDir(), "typescript"); err != nil {
		t.Errorf("typescript dispatch error: %v", err)
	}

	if _, _, err := BuildGraphForLang(t.TempDir(), "csharp"); err != nil {
		t.Errorf("csharp dispatch error: %v", err)
	}

	if _, _, err := BuildGraphForLang(t.TempDir(), "java"); err != nil {
		t.Errorf("java dispatch error: %v", err)
	}

	if _, _, err := BuildGraphForLang(t.TempDir(), "rust"); err != nil {
		t.Errorf("rust dispatch error: %v", err)
	}

	if _, _, err := BuildGraphForLang(tmp, "ruby"); err == nil {
		t.Error("expected error for unsupported language")
	}
}
