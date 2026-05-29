//ff:func feature=parse type=model control=sequence
//ff:what test: TestGoFileGetAnnotation
package model

import "testing"

func TestGoFileGetAnnotation(t *testing.T) {
	ann := &Annotation{}
	gf := &GoFile{Annotation: ann}
	if gf.GetAnnotation() != ann {
		t.Error("GetAnnotation should return the stored annotation")
	}
	if (&GoFile{}).GetAnnotation() != nil {
		t.Error("GetAnnotation should return nil when absent")
	}
}
