//ff:func feature=parse type=model control=sequence
//ff:what test: TestPythonFileGetLines
package model

import "testing"

func TestPythonFileGetLines(t *testing.T) {
	if got := (&PythonFile{Lines: 7}).GetLines(); got != 7 {
		t.Errorf("GetLines = %d, want 7", got)
	}
}
