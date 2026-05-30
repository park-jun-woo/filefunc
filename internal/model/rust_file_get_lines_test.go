//ff:func feature=parse type=model control=sequence
//ff:what test: TestRustFileGetLines
package model

import "testing"

func TestRustFileGetLines(t *testing.T) {
	if got := (&RustFile{Lines: 42}).GetLines(); got != 42 {
		t.Errorf("GetLines = %d, want 42", got)
	}
}
