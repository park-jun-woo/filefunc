//ff:func feature=parse type=util control=sequence
//ff:what test: TestParseRustAnnotationNone
package parse

import "testing"

func TestParseRustAnnotationNone(t *testing.T) {
	ann, err := ParseRustAnnotation("testdata/calculator.rs")
	if err != nil {
		t.Fatalf("ParseRustAnnotation failed: %v", err)
	}
	if ann != nil {
		t.Errorf("expected nil annotation, got %+v", ann)
	}
}
