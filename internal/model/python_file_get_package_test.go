//ff:func feature=parse type=model control=sequence
//ff:what test: TestPythonFileGetPackage
package model

import "testing"

func TestPythonFileGetPackage(t *testing.T) {
	if got := (&PythonFile{Module: "pkg.mod"}).GetPackage(); got != "pkg.mod" {
		t.Errorf("GetPackage = %q, want %q", got, "pkg.mod")
	}
}
