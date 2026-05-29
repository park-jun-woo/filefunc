//ff:func feature=parse type=model control=sequence
//ff:what test: TestGoFileGetVars
package model

import "testing"

func TestGoFileGetVars(t *testing.T) {
	gf := &GoFile{Vars: []string{"x", "y"}}
	got := gf.GetVars()
	if len(got) != 2 || got[0] != "x" || got[1] != "y" {
		t.Errorf("GetVars = %v, want [x y]", got)
	}
}
