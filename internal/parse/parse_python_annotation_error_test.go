//ff:func feature=parse type=util control=sequence
//ff:what test: TestParsePythonAnnotationError
package parse

import "testing"

func TestParsePythonAnnotationError(t *testing.T) {
	ann, err := ParsePythonAnnotation("testdata/does_not_exist.py")
	if err == nil {
		t.Fatal("expected error for missing file")
	}
	if ann != nil {
		t.Errorf("expected nil annotation, got %+v", ann)
	}
}
