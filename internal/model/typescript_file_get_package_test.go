//ff:func feature=parse type=model control=sequence
//ff:what test: TestTypeScriptFileGetPackage
package model

import "testing"

func TestTypeScriptFileGetPackage(t *testing.T) {
	if got := (&TypeScriptFile{Module: "pkg/mod"}).GetPackage(); got != "pkg/mod" {
		t.Errorf("GetPackage = %q, want %q", got, "pkg/mod")
	}
}
