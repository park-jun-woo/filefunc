//ff:func feature=parse type=util control=sequence
//ff:what test: TestParseJavaAnnotation
package parse

import "testing"

func TestParseJavaAnnotation(t *testing.T) {
	dir := t.TempDir()

	good := dir + "/Good.java"
	src := "//ff:func feature=validate type=rule control=sequence\n" +
		"//ff:what 무언가 검증\n" +
		"//ff:why 이유\n" +
		"//ff:nospace\n" +
		"package com.example;\n\nclass Good {}\n"
	if err := writeTestFile(good, src); err != nil {
		t.Fatal(err)
	}
	ann, err := ParseJavaAnnotation(good)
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

	none := dir + "/None.java"
	if err := writeTestFile(none, "package com.example;\n\nclass None {}\n"); err != nil {
		t.Fatal(err)
	}
	ann2, err := ParseJavaAnnotation(none)
	if err != nil {
		t.Fatal(err)
	}
	if ann2 != nil {
		t.Errorf("expected nil annotation for file without //ff:, got %+v", ann2)
	}

	if _, err := ParseJavaAnnotation(dir + "/Missing.java"); err == nil {
		t.Error("expected error for missing file")
	}
}
