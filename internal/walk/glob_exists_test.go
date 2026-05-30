//ff:func feature=parse type=util control=sequence
//ff:what test: TestGlobExists
package walk

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGlobExists(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	if !globExists(dir, "*.go") {
		t.Errorf("globExists(*.go) = false, want true")
	}
	if globExists(dir, "*.rs") {
		t.Errorf("globExists(*.rs) = true, want false")
	}
	// malformed pattern → filepath.Glob returns ErrBadPattern → false
	if globExists(dir, "[") {
		t.Errorf("globExists([) = true, want false on bad pattern")
	}
}
