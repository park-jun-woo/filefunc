//ff:func feature=parse type=model control=sequence
//ff:what test: TestJavaFileGetPath
package model

import "testing"

func TestJavaFileGetPath(t *testing.T) {
	if got := (&JavaFile{Path: "/a/b.java"}).GetPath(); got != "/a/b.java" {
		t.Errorf("GetPath = %q, want %q", got, "/a/b.java")
	}
}
