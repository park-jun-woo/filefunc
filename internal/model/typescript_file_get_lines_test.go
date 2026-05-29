//ff:func feature=parse type=model control=sequence
//ff:what test: TestTypeScriptFileGetLines
package model

import "testing"

func TestTypeScriptFileGetLines(t *testing.T) {
	if got := (&TypeScriptFile{Lines: 42}).GetLines(); got != 42 {
		t.Errorf("GetLines = %d, want %d", got, 42)
	}
}
