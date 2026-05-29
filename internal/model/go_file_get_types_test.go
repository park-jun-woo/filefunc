//ff:func feature=parse type=model control=sequence
//ff:what test: TestGoFileGetTypes
package model

import "testing"

func TestGoFileGetTypes(t *testing.T) {
	gf := &GoFile{Types: []string{"GoFile", "Annotation"}}
	got := gf.GetTypes()
	if len(got) != 2 || got[0] != "GoFile" || got[1] != "Annotation" {
		t.Errorf("GetTypes = %v, want [GoFile Annotation]", got)
	}
}
