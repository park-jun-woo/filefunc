//ff:func feature=parse type=model control=sequence
//ff:what test: TestTypeScriptFileGetVars
package model

import "testing"

func TestTypeScriptFileGetVars(t *testing.T) {
	tf := &TypeScriptFile{Vars: []string{"X", "Y"}}
	got := tf.GetVars()
	if len(got) != 2 || got[0] != "X" || got[1] != "Y" {
		t.Errorf("GetVars = %v, want [X Y]", got)
	}
}
