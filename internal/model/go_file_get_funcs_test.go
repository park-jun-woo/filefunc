//ff:func feature=parse type=model control=sequence
//ff:what test: TestGoFileGetFuncs
package model

import "testing"

func TestGoFileGetFuncs(t *testing.T) {
	gf := &GoFile{Funcs: []string{"A", "B"}}
	got := gf.GetFuncs()
	if len(got) != 2 || got[0] != "A" || got[1] != "B" {
		t.Errorf("GetFuncs = %v, want [A B]", got)
	}
}
