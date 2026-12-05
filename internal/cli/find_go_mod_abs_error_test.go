//ff:func feature=cli type=util control=sequence
//ff:what test: TestFindGoModAbsError
package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindGoModAbsError(t *testing.T) {
	gone := filepath.Join(t.TempDir(), "gone")
	if err := os.Mkdir(gone, 0755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(gone)
	if err := os.Remove(gone); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PWD", "")
	if _, err := filepath.Abs("x"); err == nil {
		t.Skip("filepath.Abs does not fail for a removed working directory on this platform")
	}
	if got := FindGoMod("x"); got != "go.mod" {
		t.Errorf("FindGoMod = %q, want %q", got, "go.mod")
	}
}
