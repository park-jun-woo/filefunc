//ff:func feature=parse type=model control=sequence
//ff:what test: TestPythonFileGetVars
package model

import "testing"

func TestPythonFileGetVars(t *testing.T) {
	pf := &PythonFile{Vars: []string{"X", "Y"}}
	got := pf.GetVars()
	if len(got) != 2 || got[0] != "X" || got[1] != "Y" {
		t.Errorf("GetVars = %v, want [X Y]", got)
	}
}
