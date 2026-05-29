//ff:func feature=parse type=model control=sequence
//ff:what test: TestGoFileGetHasInit
package model

import "testing"

func TestGoFileGetHasInit(t *testing.T) {
	if !(&GoFile{HasInit: true}).GetHasInit() {
		t.Error("GetHasInit should return true")
	}
	if (&GoFile{}).GetHasInit() {
		t.Error("GetHasInit should return false by default")
	}
}
