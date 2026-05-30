//ff:func feature=parse type=model control=sequence
//ff:what test: TestRustFileGetHasInit
package model

import "testing"

func TestRustFileGetHasInit(t *testing.T) {
	if (&RustFile{}).GetHasInit() {
		t.Error("GetHasInit should always return false for Rust")
	}
}
