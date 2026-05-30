//ff:func feature=parse type=model control=sequence
//ff:what test: TestCSharpFileGetFuncs
package model

import "testing"

func TestCSharpFileGetFuncs(t *testing.T) {
	cf := &CSharpFile{Funcs: []string{"f1", "f2"}}
	got := cf.GetFuncs()
	if len(got) != 2 || got[0] != "f1" || got[1] != "f2" {
		t.Errorf("GetFuncs = %v, want [f1 f2]", got)
	}
}
