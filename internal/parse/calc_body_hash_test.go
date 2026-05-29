//ff:func feature=parse type=util control=sequence
//ff:what test: TestCalcBodyHash
package parse

import "testing"

func TestCalcBodyHash(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/foo.go"
	src := "package x\n\nfunc Foo() int {\n\treturn 1\n}\n"
	if err := writeTestFile(path, src); err != nil {
		t.Fatal(err)
	}
	h1, err := CalcBodyHash(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(h1) != 8 {
		t.Errorf("hash length = %d, want 8 (%q)", len(h1), h1)
	}
	h2, err := CalcBodyHash(path)
	if err != nil {
		t.Fatal(err)
	}
	if h1 != h2 {
		t.Errorf("hash not deterministic: %q != %q", h1, h2)
	}

	noFunc := dir + "/empty.go"
	if err := writeTestFile(noFunc, "package x\n\nvar Y = 1\n"); err != nil {
		t.Fatal(err)
	}
	if _, err := CalcBodyHash(noFunc); err == nil {
		t.Errorf("expected error for file with no func")
	}

	if _, err := CalcBodyHash(dir + "/does_not_exist.go"); err == nil {
		t.Errorf("expected error for missing file")
	}

	bad := dir + "/bad.go"
	if err := writeTestFile(bad, "package x\n\nfunc Foo( {\n"); err != nil {
		t.Fatal(err)
	}
	if _, err := CalcBodyHash(bad); err == nil {
		t.Errorf("expected parse error for invalid syntax")
	}
}
