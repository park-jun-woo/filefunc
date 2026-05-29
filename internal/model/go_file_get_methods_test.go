//ff:func feature=parse type=model control=sequence
//ff:what test: TestGoFileGetMethods
package model

import "testing"

func TestGoFileGetMethods(t *testing.T) {
	gf := &GoFile{Methods: []string{"M1", "M2"}}
	got := gf.GetMethods()
	if len(got) != 2 || got[0] != "M1" || got[1] != "M2" {
		t.Errorf("GetMethods = %v, want [M1 M2]", got)
	}
}
