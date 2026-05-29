//ff:func feature=parse type=util control=sequence
//ff:what test: TestApplyAnnotationLine
package parse

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestApplyAnnotationLine(t *testing.T) {
	ann := &model.Annotation{}
	ApplyAnnotationLine(ann, "func", "feature=validate type=rule")
	ApplyAnnotationLine(ann, "type", "feature=parse type=model")
	ApplyAnnotationLine(ann, "what", "does a thing")
	ApplyAnnotationLine(ann, "why", "for a reason")
	ApplyAnnotationLine(ann, "checked", "llm=gpt hash=abcd1234")
	ApplyAnnotationLine(ann, "unknown", "ignored")

	if ann.Func["feature"] != "validate" {
		t.Errorf("Func feature = %q, want %q", ann.Func["feature"], "validate")
	}
	if ann.Func["type"] != "rule" {
		t.Errorf("Func type = %q, want %q", ann.Func["type"], "rule")
	}
	if ann.Type["feature"] != "parse" {
		t.Errorf("Type feature = %q, want %q", ann.Type["feature"], "parse")
	}
	if ann.What != "does a thing" {
		t.Errorf("What = %q, want %q", ann.What, "does a thing")
	}
	if ann.Why != "for a reason" {
		t.Errorf("Why = %q, want %q", ann.Why, "for a reason")
	}
	if ann.Checked["hash"] != "abcd1234" {
		t.Errorf("Checked hash = %q, want %q", ann.Checked["hash"], "abcd1234")
	}
}
