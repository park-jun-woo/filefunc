//ff:func feature=parse type=model control=sequence
//ff:what test: TestPythonFileGetPath
package model

import "testing"

func TestPythonFileGetPath(t *testing.T) {
	if got := (&PythonFile{Path: "pkg/mod.py"}).GetPath(); got != "pkg/mod.py" {
		t.Errorf("GetPath = %q, want %q", got, "pkg/mod.py")
	}
}
