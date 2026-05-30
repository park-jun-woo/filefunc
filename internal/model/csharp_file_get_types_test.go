//ff:func feature=parse type=model control=sequence
//ff:what test: TestCSharpFileGetTypes
package model

import "testing"

func TestCSharpFileGetTypes(t *testing.T) {
	cf := &CSharpFile{Classes: []string{"C"}, Interfaces: []string{"I"}}
	got := cf.GetTypes()
	if len(got) != 2 || got[0] != "C" || got[1] != "I" {
		t.Errorf("GetTypes = %v, want [C I]", got)
	}
}
