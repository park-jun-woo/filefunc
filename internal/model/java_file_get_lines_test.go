//ff:func feature=parse type=model control=sequence
//ff:what test: TestJavaFileGetLines
package model

import "testing"

func TestJavaFileGetLines(t *testing.T) {
	if got := (&JavaFile{Lines: 42}).GetLines(); got != 42 {
		t.Errorf("GetLines = %d, want 42", got)
	}
}
