//ff:func feature=parse type=util control=sequence
//ff:what test: TestExtractUses
package parse

import "testing"

func TestExtractUses(t *testing.T) {
	dir := t.TempDir()
	src := "package mypkg\n\nvar X = 1\n\nfunc init() { var z Local; _ = z }\n\nfunc Foo() {\n\tvar a Local\n\t_ = a\n}\n"
	path := dir + "/foo.go"
	if err := writeTestFile(path, src); err != nil {
		t.Fatal(err)
	}
	projTypes := map[string]bool{"Local": true}
	uses, err := ExtractUses(path, "mymod", projTypes)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(uses) != 1 || uses[0] != "Local" {
		t.Errorf("uses = %v, want [Local]", uses)
	}

	bad := dir + "/bad.go"
	if err := writeTestFile(bad, "package x\n\nfunc Foo( {\n"); err != nil {
		t.Fatal(err)
	}
	if _, err := ExtractUses(bad, "mymod", projTypes); err == nil {
		t.Errorf("expected parse error for invalid syntax")
	}
}
