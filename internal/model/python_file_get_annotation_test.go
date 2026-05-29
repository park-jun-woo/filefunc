//ff:func feature=parse type=model control=sequence
//ff:what test: TestPythonFileGetAnnotation
package model

import "testing"

func TestPythonFileGetAnnotation(t *testing.T) {
	ann := &Annotation{}
	pf := &PythonFile{Annotation: ann}
	if pf.GetAnnotation() != ann {
		t.Error("GetAnnotation should return the stored annotation")
	}
	if (&PythonFile{}).GetAnnotation() != nil {
		t.Error("GetAnnotation should return nil when absent")
	}
}
