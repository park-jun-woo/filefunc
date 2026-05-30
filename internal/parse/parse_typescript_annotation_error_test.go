//ff:func feature=parse type=util control=sequence
//ff:what test: TestParseTypeScriptAnnotationError
package parse

import "testing"

func TestParseTypeScriptAnnotationError(t *testing.T) {
	ann, err := ParseTypeScriptAnnotation("testdata/does_not_exist.ts")
	if err == nil {
		t.Fatal("expected error for missing file")
	}
	if ann != nil {
		t.Errorf("expected nil annotation, got %+v", ann)
	}
}
