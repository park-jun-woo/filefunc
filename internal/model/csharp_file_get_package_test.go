//ff:func feature=parse type=model control=sequence
//ff:what test: TestCSharpFileGetPackage
package model

import "testing"

func TestCSharpFileGetPackage(t *testing.T) {
	if got := (&CSharpFile{Module: "Foo.Bar"}).GetPackage(); got != "Foo.Bar" {
		t.Errorf("GetPackage = %q, want %q", got, "Foo.Bar")
	}
}
