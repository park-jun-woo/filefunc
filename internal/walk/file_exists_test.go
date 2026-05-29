//ff:func feature=parse type=util control=sequence
//ff:what test: TestFileExists
package walk

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFileExists(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "present.txt"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	if !fileExists(dir, "present.txt") {
		t.Errorf("fileExists(present.txt) = false, want true")
	}
	if fileExists(dir, "missing.txt") {
		t.Errorf("fileExists(missing.txt) = true, want false")
	}
}
