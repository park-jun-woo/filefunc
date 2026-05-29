//ff:func feature=parse type=model control=sequence
//ff:what test: TestGoFileGetPackage
package model

import "testing"

func TestGoFileGetPackage(t *testing.T) {
	if got := (&GoFile{Package: "model"}).GetPackage(); got != "model" {
		t.Errorf("GetPackage = %q, want %q", got, "model")
	}
}
