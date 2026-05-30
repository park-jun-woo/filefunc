//ff:func feature=parse type=model control=sequence
//ff:what test: TestRustFileGetMethods
package model

import "testing"

func TestRustFileGetMethods(t *testing.T) {
	rf := &RustFile{Methods: []string{"M1", "M2"}}
	got := rf.GetMethods()
	if len(got) != 2 || got[0] != "M1" || got[1] != "M2" {
		t.Errorf("GetMethods = %v, want [M1 M2]", got)
	}
}
