//ff:func feature=parse type=model control=sequence
//ff:what test: TestTypeScriptFileGetFuncs
package model

import "testing"

func TestTypeScriptFileGetFuncs(t *testing.T) {
	tf := &TypeScriptFile{Funcs: []string{"a", "b"}}
	got := tf.GetFuncs()
	if len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Errorf("GetFuncs = %v, want [a b]", got)
	}
}
