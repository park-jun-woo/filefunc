//ff:func feature=parse type=model control=sequence
//ff:what test: TestCSharpFileGetMethods
package model

import "testing"

func TestCSharpFileGetMethods(t *testing.T) {
	cf := &CSharpFile{Methods: []string{"m1"}, Constructors: []string{"c1"}}
	got := cf.GetMethods()
	if len(got) != 2 || got[0] != "m1" || got[1] != "c1" {
		t.Errorf("GetMethods = %v, want [m1 c1]", got)
	}
}
