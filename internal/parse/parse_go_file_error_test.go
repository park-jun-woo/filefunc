//ff:func feature=parse type=util control=sequence
//ff:what test: TestParseGoFileError
package parse

import "testing"

func TestParseGoFileError(t *testing.T) {
	dir := t.TempDir()
	bad := dir + "/broken.go"
	if err := writeTestFile(bad, "package x\nfunc Foo( {\n"); err != nil {
		t.Fatal(err)
	}
	if _, err := ParseGoFile(bad); err == nil {
		t.Error("expected parse error for malformed Go source, got nil")
	}
}
