//ff:func feature=parse type=model control=sequence
//ff:what test: TestPythonFileGetFuncs
package model

import "testing"

func TestPythonFileGetFuncs(t *testing.T) {
	pf := &PythonFile{Funcs: []string{"a", "b"}}
	got := pf.GetFuncs()
	if len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Errorf("GetFuncs = %v, want [a b]", got)
	}
}
