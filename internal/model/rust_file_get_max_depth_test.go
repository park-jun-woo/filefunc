//ff:func feature=parse type=model control=sequence
//ff:what test: TestRustFileGetMaxDepth
package model

import "testing"

func TestRustFileGetMaxDepth(t *testing.T) {
	if got := (&RustFile{MaxDepth: 3}).GetMaxDepth(); got != 3 {
		t.Errorf("GetMaxDepth = %d, want 3", got)
	}
}
