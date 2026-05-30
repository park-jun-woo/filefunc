//ff:func feature=parse type=model control=sequence
//ff:what test: TestRustFileGetAnnotation
package model

import "testing"

func TestRustFileGetAnnotation(t *testing.T) {
	ann := &Annotation{}
	rf := &RustFile{Annotation: ann}
	if rf.GetAnnotation() != ann {
		t.Error("GetAnnotation should return the stored annotation")
	}
	if (&RustFile{}).GetAnnotation() != nil {
		t.Error("GetAnnotation should return nil when absent")
	}
}
