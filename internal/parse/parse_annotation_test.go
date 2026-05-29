//ff:func feature=parse type=util control=sequence
//ff:what test: TestParseAnnotation
package parse

import "testing"

func TestParseAnnotation(t *testing.T) {
	dir := t.TempDir()

	good := dir + "/good.go"
	src := "//ff:func feature=validate type=rule control=sequence\n" +
		"//ff:what 무언가 검증\n" +
		"//ff:why 이유\n" +
		"//ff:nospace\n" +
		"// regular comment\n" +
		"package x\n\nfunc Foo() {}\n"
	if err := writeTestFile(good, src); err != nil {
		t.Fatal(err)
	}
	ann, err := ParseAnnotation(good)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ann == nil {
		t.Fatal("annotation is nil")
	}
	if ann.Func["feature"] != "validate" {
		t.Errorf("feature = %q, want validate", ann.Func["feature"])
	}
	if ann.What != "무언가 검증" {
		t.Errorf("what = %q", ann.What)
	}
	if ann.Why != "이유" {
		t.Errorf("why = %q", ann.Why)
	}

	none := dir + "/none.go"
	if err := writeTestFile(none, "package x\n\nfunc Bar() {}\n"); err != nil {
		t.Fatal(err)
	}
	ann2, err := ParseAnnotation(none)
	if err != nil {
		t.Fatal(err)
	}
	if ann2 != nil {
		t.Errorf("expected nil annotation for file without //ff:, got %+v", ann2)
	}

	if _, err := ParseAnnotation(dir + "/missing.go"); err == nil {
		t.Error("expected error for missing file")
	}
}
