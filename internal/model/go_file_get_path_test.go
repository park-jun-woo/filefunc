//ff:func feature=parse type=model control=sequence
//ff:what test: TestGoFileGetPath
package model

import "testing"

func TestGoFileGetPath(t *testing.T) {
	if got := (&GoFile{Path: "internal/model/go_file.go"}).GetPath(); got != "internal/model/go_file.go" {
		t.Errorf("GetPath = %q, want %q", got, "internal/model/go_file.go")
	}
}
