//ff:func feature=parse type=model control=sequence
//ff:what test: TestCSharpFileGetHasInit
package model

import "testing"

func TestCSharpFileGetHasInit(t *testing.T) {
	if got := (&CSharpFile{}).GetHasInit(); got != false {
		t.Errorf("GetHasInit = %v, want false", got)
	}
}
