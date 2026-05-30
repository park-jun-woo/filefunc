//ff:func feature=parse type=model control=sequence
//ff:what test: TestJavaFileGetVars
package model

import "testing"

func TestJavaFileGetVars(t *testing.T) {
	jf := &JavaFile{Vars: []string{"X", "Y"}}
	got := jf.GetVars()
	if len(got) != 2 || got[0] != "X" || got[1] != "Y" {
		t.Errorf("GetVars = %v, want [X Y]", got)
	}
}
