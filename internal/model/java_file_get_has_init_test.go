//ff:func feature=parse type=model control=sequence
//ff:what test: TestJavaFileGetHasInit
package model

import "testing"

func TestJavaFileGetHasInit(t *testing.T) {
	if (&JavaFile{}).GetHasInit() {
		t.Error("GetHasInit = true, want false")
	}
}
