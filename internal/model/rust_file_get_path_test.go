//ff:func feature=parse type=model control=sequence
//ff:what test: TestRustFileGetPath
package model

import "testing"

func TestRustFileGetPath(t *testing.T) {
	if got := (&RustFile{Path: "src/lib.rs"}).GetPath(); got != "src/lib.rs" {
		t.Errorf("GetPath = %q, want %q", got, "src/lib.rs")
	}
}
