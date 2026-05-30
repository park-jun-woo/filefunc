//ff:func feature=parse type=util control=sequence
//ff:what test: TestParseRustAnnotationError
package parse

import "testing"

func TestParseRustAnnotationError(t *testing.T) {
	ann, err := ParseRustAnnotation("testdata/does_not_exist.rs")
	if err == nil {
		t.Fatal("expected error for missing file")
	}
	if ann != nil {
		t.Errorf("expected nil annotation, got %+v", ann)
	}
}
