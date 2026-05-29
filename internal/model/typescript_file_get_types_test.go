//ff:func feature=parse type=model control=sequence
//ff:what test: TestTypeScriptFileGetTypes
package model

import "testing"

func TestTypeScriptFileGetTypes(t *testing.T) {
	tf := &TypeScriptFile{
		Classes:     []string{"C"},
		Interfaces:  []string{"I"},
		TypeAliases: []string{"T"},
	}
	got := tf.GetTypes()
	if len(got) != 3 || got[0] != "C" || got[1] != "I" || got[2] != "T" {
		t.Errorf("GetTypes = %v, want [C I T]", got)
	}
}
