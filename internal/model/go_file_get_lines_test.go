//ff:func feature=parse type=model control=sequence
//ff:what test: TestGoFileGetLines
package model

import "testing"

func TestGoFileGetLines(t *testing.T) {
	if got := (&GoFile{Lines: 42}).GetLines(); got != 42 {
		t.Errorf("GetLines = %d, want 42", got)
	}
}
