//ff:func feature=validate type=util control=sequence
//ff:what test: TestCheckCircularImport
package validate

import (
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/filefunc/internal/parse"
)

func TestCheckCircularImport(t *testing.T) {
	// circular imports → I1 violation
	circRoot, _ := filepath.Abs("testdata/py_circular")
	circFiles, err := parse.ParsePythonFiles([]string{
		filepath.Join(circRoot, "a.py"),
		filepath.Join(circRoot, "b.py"),
		filepath.Join(circRoot, "c.py"),
	})
	if err != nil {
		t.Fatal(err)
	}
	cv := CheckCircularImport(circFiles, circRoot)
	if len(cv) == 0 || cv[0].Rule != "I1" {
		t.Errorf("circular: expected I1, got %v", cv)
	}

	// acyclic imports → no violation
	okRoot, _ := filepath.Abs("testdata/py_no_circular")
	okFiles, err := parse.ParsePythonFiles([]string{
		filepath.Join(okRoot, "a.py"),
		filepath.Join(okRoot, "b.py"),
		filepath.Join(okRoot, "c.py"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := CheckCircularImport(okFiles, okRoot); len(got) != 0 {
		t.Errorf("acyclic: expected none, got %v", got)
	}
}
