//ff:func feature=cli type=util control=sequence
//ff:what test: TestBuildGraphTypeScript
package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBuildGraphTypeScript(t *testing.T) {
	g, files, err := BuildGraphTypeScript(t.TempDir())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if g == nil {
		t.Fatal("expected non-nil call graph")
	}
	if len(files) != 0 {
		t.Errorf("expected no files in empty dir, got %d", len(files))
	}

	bad := t.TempDir()
	sub := filepath.Join(bad, "sub")
	os.Mkdir(sub, 0000)
	defer os.Chmod(sub, 0755)
	if _, _, err := BuildGraphTypeScript(bad); err == nil {
		t.Log("walk error path not triggered on this platform")
	}
}
