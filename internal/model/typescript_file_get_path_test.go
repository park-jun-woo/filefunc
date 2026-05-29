//ff:func feature=parse type=model control=sequence
//ff:what test: TestTypeScriptFileGetPath
package model

import "testing"

func TestTypeScriptFileGetPath(t *testing.T) {
	if got := (&TypeScriptFile{Path: "src/mod.ts"}).GetPath(); got != "src/mod.ts" {
		t.Errorf("GetPath = %q, want %q", got, "src/mod.ts")
	}
}
