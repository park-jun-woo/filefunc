//ff:func feature=parse type=model control=sequence
//ff:what test: TestRustFileGetLang
package model

import "testing"

func TestRustFileGetLang(t *testing.T) {
	if got := (&RustFile{}).GetLang(); got != "rust" {
		t.Errorf("GetLang = %q, want %q", got, "rust")
	}
}
