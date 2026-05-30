//ff:func feature=parse type=model control=sequence
//ff:what test: TestJavaFileGetMethods
package model

import "testing"

func TestJavaFileGetMethods(t *testing.T) {
	jf := &JavaFile{Methods: []string{"m"}, Constructors: []string{"c"}}
	got := jf.GetMethods()
	if len(got) != 2 || got[0] != "m" || got[1] != "c" {
		t.Errorf("GetMethods = %v, want [m c]", got)
	}
}
