//ff:func feature=parse type=model control=sequence
//ff:what test: TestGoFileGetLang
package model

import "testing"

func TestGoFileGetLang(t *testing.T) {
	if got := (&GoFile{}).GetLang(); got != "go" {
		t.Errorf("GetLang = %q, want %q", got, "go")
	}
}
