//ff:func feature=validate type=util control=sequence
//ff:what test: resolvePythonImport covers empty, external, dots-only, out-of-root, and resolved cases
package validate

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolvePythonImport(t *testing.T) {
	root, err := filepath.Abs("testdata/py_circular")
	if err != nil {
		t.Fatal(err)
	}
	fromFile := filepath.Join(root, "a.py")

	// empty module → ""
	if got := resolvePythonImport(fromFile, "", root); got != "" {
		t.Errorf("empty module: got %q, want \"\"", got)
	}
	// external (no dots) → ""
	if got := resolvePythonImport(fromFile, "os", root); got != "" {
		t.Errorf("external module: got %q, want \"\"", got)
	}
	// dots only, no rest → ""
	if got := resolvePythonImport(fromFile, ".", root); got != "" {
		t.Errorf("dots-only module: got %q, want \"\"", got)
	}
	// resolved in-project relative import
	got := resolvePythonImport(fromFile, ".b", root)
	want := filepath.Join(root, "b.py")
	if got != want {
		t.Errorf("relative module: got %q, want %q", got, want)
	}
	// resolves above root via extra dots → outside root → ""
	if got := resolvePythonImport(fromFile, "...outside", root); got != "" {
		t.Errorf("out-of-root module: got %q, want \"\"", got)
	}

	// candidate is absolute & under root but the file does not exist → os.Stat error → ""
	if got := resolvePythonImport(fromFile, ".does_not_exist", root); got != "" {
		t.Errorf("missing file: got %q, want \"\"", got)
	}

	// filepath.Abs error paths: remove cwd while relative paths are given.
	orig, _ := os.Getwd()
	tmp, err := os.MkdirTemp("", "tsma_cwd")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(tmp); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(orig)
	os.RemoveAll(tmp)

	// relative fromFile → candidate Abs fails (line 48)
	if got := resolvePythonImport("rel/a.py", ".b", "rel"); got != "" {
		t.Errorf("candidate abs error: got %q, want \"\"", got)
	}
	// absolute fromFile (candidate Abs ok) but relative root → root Abs fails (line 53)
	if got := resolvePythonImport(fromFile, ".b", "rel"); got != "" {
		t.Errorf("root abs error: got %q, want \"\"", got)
	}
}
