//ff:func feature=parse type=model control=sequence
//ff:what test: TestPythonFileGetMethods
package model

import "testing"

func TestPythonFileGetMethods(t *testing.T) {
	pf := &PythonFile{Methods: []string{"m1", "m2"}}
	got := pf.GetMethods()
	if len(got) != 2 || got[0] != "m1" || got[1] != "m2" {
		t.Errorf("GetMethods = %v, want [m1 m2]", got)
	}
}
