//ff:func feature=parse type=model control=sequence
//ff:what test: TestJavaFileGetTypes
package model

import "testing"

func TestJavaFileGetTypes(t *testing.T) {
	jf := &JavaFile{Classes: []string{"C"}, Interfaces: []string{"I"}}
	got := jf.GetTypes()
	if len(got) != 2 || got[0] != "C" || got[1] != "I" {
		t.Errorf("GetTypes = %v, want [C I]", got)
	}
}
