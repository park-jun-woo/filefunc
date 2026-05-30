//ff:func feature=parse type=util control=sequence
//ff:what test: TestParseRustAnnotation
package parse

import "testing"

func TestParseRustAnnotation(t *testing.T) {
	ann, err := ParseRustAnnotation("testdata/annotated.rs")
	if err != nil {
		t.Fatalf("ParseRustAnnotation failed: %v", err)
	}
	if ann == nil {
		t.Fatal("annotation is nil")
	}
	if ann.Func["feature"] != "validate" {
		t.Errorf("feature = %q, want %q", ann.Func["feature"], "validate")
	}
	if ann.Func["type"] != "rule" {
		t.Errorf("type = %q, want %q", ann.Func["type"], "rule")
	}
	if ann.What != "유효성 검증 룰 적용" {
		t.Errorf("What = %q, want %q", ann.What, "유효성 검증 룰 적용")
	}
}
