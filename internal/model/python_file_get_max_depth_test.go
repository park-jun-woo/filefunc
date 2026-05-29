//ff:func feature=parse type=model control=sequence
//ff:what test: TestPythonFileGetMaxDepth
package model

import "testing"

func TestPythonFileGetMaxDepth(t *testing.T) {
	if got := (&PythonFile{MaxDepth: 3}).GetMaxDepth(); got != 3 {
		t.Errorf("GetMaxDepth = %d, want 3", got)
	}
}
