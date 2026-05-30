//ff:func feature=parse type=model control=sequence
//ff:what test: TestCSharpFileGetLang
package model

import "testing"

func TestCSharpFileGetLang(t *testing.T) {
	if got := (&CSharpFile{}).GetLang(); got != "csharp" {
		t.Errorf("GetLang = %q, want csharp", got)
	}
}
