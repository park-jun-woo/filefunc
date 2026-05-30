//ff:func feature=parse type=model control=sequence
//ff:what test: TestJavaFileGetMaxDepth
package model

import "testing"

func TestJavaFileGetMaxDepth(t *testing.T) {
	if got := (&JavaFile{MaxDepth: 3}).GetMaxDepth(); got != 3 {
		t.Errorf("GetMaxDepth = %d, want 3", got)
	}
}
