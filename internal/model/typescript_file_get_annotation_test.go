//ff:func feature=parse type=model control=sequence
//ff:what test: TestTypeScriptFileGetAnnotation
package model

import "testing"

func TestTypeScriptFileGetAnnotation(t *testing.T) {
	ann := &Annotation{}
	tf := &TypeScriptFile{Annotation: ann}
	if tf.GetAnnotation() != ann {
		t.Error("GetAnnotation should return the stored annotation")
	}
	if (&TypeScriptFile{}).GetAnnotation() != nil {
		t.Error("GetAnnotation should return nil when absent")
	}
}
