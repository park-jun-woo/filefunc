//ff:func feature=parse type=model control=sequence
//ff:what test: TestTypeScriptFileGetMethods
package model

import "testing"

func TestTypeScriptFileGetMethods(t *testing.T) {
	tf := &TypeScriptFile{Methods: []string{"m1", "m2"}}
	got := tf.GetMethods()
	if len(got) != 2 || got[0] != "m1" || got[1] != "m2" {
		t.Errorf("GetMethods = %v, want [m1 m2]", got)
	}
}
