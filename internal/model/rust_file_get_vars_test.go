//ff:func feature=parse type=model control=sequence
//ff:what test: TestRustFileGetVars
package model

import "testing"

func TestRustFileGetVars(t *testing.T) {
	rf := &RustFile{Vars: []string{"X", "Y"}}
	got := rf.GetVars()
	if len(got) != 2 || got[0] != "X" || got[1] != "Y" {
		t.Errorf("GetVars = %v, want [X Y]", got)
	}
}
