//ff:func feature=validate type=util control=sequence
//ff:what test: resolveFileImports resolves in-project imports and drops externals
package validate

import (
	"path/filepath"
	"testing"
)

func TestResolveFileImports(t *testing.T) {
	root, err := filepath.Abs("testdata/py_circular")
	if err != nil {
		t.Fatal(err)
	}
	fromFile := filepath.Join(root, "a.py")
	mods := []string{".b", "os", ".nonexistent"}
	got := resolveFileImports(fromFile, mods, root)
	want := filepath.Join(root, "b.py")
	if len(got) != 1 || got[0] != want {
		t.Errorf("resolveFileImports = %v, want [%s]", got, want)
	}
}
