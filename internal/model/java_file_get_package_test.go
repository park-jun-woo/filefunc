//ff:func feature=parse type=model control=sequence
//ff:what test: TestJavaFileGetPackage
package model

import "testing"

func TestJavaFileGetPackage(t *testing.T) {
	if got := (&JavaFile{Module: "com.foo"}).GetPackage(); got != "com.foo" {
		t.Errorf("GetPackage = %q, want %q", got, "com.foo")
	}
}
