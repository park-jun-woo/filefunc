//ff:func feature=parse type=util control=sequence
//ff:what test: TestParsePythonAnnotationBare
package parse

import "testing"

func TestParsePythonAnnotationBare(t *testing.T) {
	ann, err := ParsePythonAnnotation("testdata/bare_directive.py")
	if err != nil {
		t.Fatalf("ParsePythonAnnotation failed: %v", err)
	}
	if ann == nil {
		t.Fatal("annotation is nil")
	}
	if ann.Func["feature"] != "validate" {
		t.Errorf("feature = %q, want %q", ann.Func["feature"], "validate")
	}
}
