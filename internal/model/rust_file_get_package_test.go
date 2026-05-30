//ff:func feature=parse type=model control=sequence
//ff:what test: TestRustFileGetPackage
package model

import "testing"

func TestRustFileGetPackage(t *testing.T) {
	if got := (&RustFile{Module: "crate::foo"}).GetPackage(); got != "crate::foo" {
		t.Errorf("GetPackage = %q, want %q", got, "crate::foo")
	}
}
