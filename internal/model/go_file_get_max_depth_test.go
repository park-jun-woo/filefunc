//ff:func feature=parse type=model control=sequence
//ff:what test: TestGoFileGetMaxDepth
package model

import "testing"

func TestGoFileGetMaxDepth(t *testing.T) {
	if got := (&GoFile{MaxDepth: 3}).GetMaxDepth(); got != 3 {
		t.Errorf("GetMaxDepth = %d, want 3", got)
	}
}
