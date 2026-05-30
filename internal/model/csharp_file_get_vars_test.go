//ff:func feature=parse type=model control=sequence
//ff:what test: TestCSharpFileGetVars
package model

import "testing"

func TestCSharpFileGetVars(t *testing.T) {
	cf := &CSharpFile{Vars: []string{"X", "Y"}}
	got := cf.GetVars()
	if len(got) != 2 || got[0] != "X" || got[1] != "Y" {
		t.Errorf("GetVars = %v, want [X Y]", got)
	}
}
