//ff:func feature=parse type=model control=sequence
//ff:what test: TestCSharpFileGetLines
package model

import "testing"

func TestCSharpFileGetLines(t *testing.T) {
	if got := (&CSharpFile{Lines: 42}).GetLines(); got != 42 {
		t.Errorf("GetLines = %d, want %d", got, 42)
	}
}
