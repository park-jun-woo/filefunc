//ff:func feature=parse type=model control=sequence
//ff:what test: TestTypeScriptFileGetHasInit
package model

import "testing"

func TestTypeScriptFileGetHasInit(t *testing.T) {
	if (&TypeScriptFile{}).GetHasInit() {
		t.Error("GetHasInit should always be false for TypeScriptFile")
	}
}
