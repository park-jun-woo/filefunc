//ff:func feature=parse type=model control=sequence
//ff:what test: TestCSharpFileGetMaxDepth
package model

import "testing"

func TestCSharpFileGetMaxDepth(t *testing.T) {
	if got := (&CSharpFile{MaxDepth: 3}).GetMaxDepth(); got != 3 {
		t.Errorf("GetMaxDepth = %d, want %d", got, 3)
	}
}
