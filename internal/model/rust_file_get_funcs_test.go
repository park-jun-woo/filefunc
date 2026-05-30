//ff:func feature=parse type=model control=sequence
//ff:what test: TestRustFileGetFuncs
package model

import "testing"

func TestRustFileGetFuncs(t *testing.T) {
	rf := &RustFile{Funcs: []string{"A", "B"}}
	got := rf.GetFuncs()
	if len(got) != 2 || got[0] != "A" || got[1] != "B" {
		t.Errorf("GetFuncs = %v, want [A B]", got)
	}
}
