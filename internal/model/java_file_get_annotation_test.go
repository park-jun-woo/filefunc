//ff:func feature=parse type=model control=sequence
//ff:what test: TestJavaFileGetAnnotation
package model

import "testing"

func TestJavaFileGetAnnotation(t *testing.T) {
	ann := &Annotation{What: "x"}
	if got := (&JavaFile{Annotation: ann}).GetAnnotation(); got != ann {
		t.Errorf("GetAnnotation = %v, want %v", got, ann)
	}
}
