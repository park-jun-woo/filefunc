//ff:func feature=parse type=util control=sequence
//ff:what test: TestRustLanguage
package tsitter

import "testing"

func TestRustLanguage(t *testing.T) {
	if RustLanguage() == nil {
		t.Fatal("RustLanguage returned nil")
	}
}
