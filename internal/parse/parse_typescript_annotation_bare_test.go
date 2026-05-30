//ff:func feature=parse type=util control=sequence
//ff:what test: TestParseTypeScriptAnnotationBare
package parse

import "testing"

func TestParseTypeScriptAnnotationBare(t *testing.T) {
	ann, err := ParseTypeScriptAnnotation("testdata/ts_bare_directive.ts")
	if err != nil {
		t.Fatalf("ParseTypeScriptAnnotation failed: %v", err)
	}
	if ann == nil {
		t.Fatal("annotation is nil")
	}
	if ann.Func["feature"] != "validate" {
		t.Errorf("feature = %q, want %q", ann.Func["feature"], "validate")
	}
}
