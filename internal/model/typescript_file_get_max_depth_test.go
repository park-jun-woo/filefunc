//ff:func feature=parse type=model control=sequence
//ff:what test: TestTypeScriptFileGetMaxDepth
package model

import "testing"

func TestTypeScriptFileGetMaxDepth(t *testing.T) {
	if got := (&TypeScriptFile{MaxDepth: 3}).GetMaxDepth(); got != 3 {
		t.Errorf("GetMaxDepth = %d, want %d", got, 3)
	}
}
