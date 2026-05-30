//ff:func feature=parse type=model control=sequence
//ff:what test: TestCSharpFileGetPath
package model

import "testing"

func TestCSharpFileGetPath(t *testing.T) {
	if got := (&CSharpFile{Path: "a.cs"}).GetPath(); got != "a.cs" {
		t.Errorf("GetPath = %q, want a.cs", got)
	}
}
