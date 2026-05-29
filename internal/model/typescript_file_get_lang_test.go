//ff:func feature=parse type=model control=sequence
//ff:what test: TestTypeScriptFileGetLang
package model

import "testing"

func TestTypeScriptFileGetLang(t *testing.T) {
	if got := (&TypeScriptFile{}).GetLang(); got != "typescript" {
		t.Errorf("GetLang = %q, want %q", got, "typescript")
	}
}
