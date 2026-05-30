//ff:func feature=parse type=model control=sequence
//ff:what test: TestCSharpFileGetAnnotation
package model

import "testing"

func TestCSharpFileGetAnnotation(t *testing.T) {
	ann := &Annotation{What: "x"}
	if got := (&CSharpFile{Annotation: ann}).GetAnnotation(); got != ann {
		t.Errorf("GetAnnotation = %v, want %v", got, ann)
	}
}
