//ff:func feature=parse type=model control=sequence
//ff:what test: TestRustFileGetTypes
package model

import "testing"

func TestRustFileGetTypes(t *testing.T) {
	rf := &RustFile{Types: []string{"Foo", "Bar"}}
	got := rf.GetTypes()
	if len(got) != 2 || got[0] != "Foo" || got[1] != "Bar" {
		t.Errorf("GetTypes = %v, want [Foo Bar]", got)
	}
}
