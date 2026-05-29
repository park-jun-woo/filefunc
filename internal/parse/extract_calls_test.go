//ff:func feature=parse type=util control=sequence
//ff:what test: TestExtractCalls
package parse

import "testing"

func TestExtractCalls(t *testing.T) {
	dir := t.TempDir()
	src := "package mypkg\n\nvar X = 1\n\nfunc init() { Helper() }\n\nfunc Caller() {\n\tLocal()\n}\n"
	path := dir + "/caller.go"
	if err := writeTestFile(path, src); err != nil {
		t.Fatal(err)
	}
	projFuncs := map[string]string{"Local": "mypkg", "Helper": "mypkg"}
	calls, err := ExtractCalls(path, "mymod", projFuncs, "mypkg")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(calls) != 1 || calls[0] != "mypkg.Local" {
		t.Errorf("calls = %v, want [mypkg.Local]", calls)
	}

	bad := dir + "/bad.go"
	if err := writeTestFile(bad, "package x\n\nfunc Foo( {\n"); err != nil {
		t.Fatal(err)
	}
	if _, err := ExtractCalls(bad, "mymod", projFuncs, "mypkg"); err == nil {
		t.Errorf("expected parse error for invalid syntax")
	}
}
