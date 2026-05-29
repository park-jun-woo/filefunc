//ff:func feature=parse type=model control=sequence
//ff:what test: TestPythonFileGetTypes
package model

import "testing"

func TestPythonFileGetTypes(t *testing.T) {
	pf := &PythonFile{Classes: []string{"Foo", "Bar"}}
	got := pf.GetTypes()
	if len(got) != 2 || got[0] != "Foo" || got[1] != "Bar" {
		t.Errorf("GetTypes = %v, want [Foo Bar]", got)
	}
}
