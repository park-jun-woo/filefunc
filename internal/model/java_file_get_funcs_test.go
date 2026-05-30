//ff:func feature=parse type=model control=sequence
//ff:what test: TestJavaFileGetFuncs
package model

import "testing"

func TestJavaFileGetFuncs(t *testing.T) {
	jf := &JavaFile{Funcs: []string{"f1", "f2"}}
	got := jf.GetFuncs()
	if len(got) != 2 || got[0] != "f1" || got[1] != "f2" {
		t.Errorf("GetFuncs = %v, want [f1 f2]", got)
	}
}
