//ff:func feature=validate type=util control=sequence
//ff:what test: TestInCodebook
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestInCodebook(t *testing.T) {
	cb := &model.Codebook{
		Required: map[string]map[string]string{
			"feature": {"validate": "desc"},
			"type":    {"rule": "desc"},
		},
	}

	// nil codebook → no violation
	withAnn := &model.GoFile{Path: "x.go", Annotation: &model.Annotation{
		Func: map[string]string{"feature": "validate", "type": "rule"}}}
	a2 := &InCodebookBacking{Direction: "value→codebook", Rule: "A2"}
	expectNoViolation(t, ruleViolations(InCodebook, withAnn, nil, a2))

	// value→codebook with bad value → A2 violation
	badVal := &model.GoFile{Path: "bad.go", Annotation: &model.Annotation{
		Func: map[string]string{"feature": "nope", "type": "rule"}}}
	if ok, ev := InCodebook(badVal.GetPath(), &ValidateGround{File: badVal, Codebook: cb}, a2); !ok {
		t.Errorf("expected A2 violation for bad value")
	} else {
		expectViolation(t, ev.([]model.Violation), "A2")
	}

	// value→codebook all valid → no violation
	if ok, _ := InCodebook(withAnn.GetPath(), &ValidateGround{File: withAnn, Codebook: cb}, a2); ok {
		t.Errorf("expected no A2 violation for valid values")
	}

	// codebook→annotation missing required key → A8 violation
	a8 := &InCodebookBacking{Direction: "codebook→annotation", Rule: "A8"}
	missing := &model.GoFile{Path: "miss.go", Annotation: &model.Annotation{
		Func: map[string]string{"feature": "validate"}}}
	if ok, ev := InCodebook(missing.GetPath(), &ValidateGround{File: missing, Codebook: cb}, a8); !ok {
		t.Errorf("expected A8 violation for missing required key")
	} else {
		expectViolation(t, ev.([]model.Violation), "A8")
	}

	// unknown direction → no violation
	unknown := &InCodebookBacking{Direction: "weird", Rule: "A2"}
	if ok, _ := InCodebook(withAnn.GetPath(), &ValidateGround{File: withAnn, Codebook: cb}, unknown); ok {
		t.Errorf("unknown direction: expected no violation")
	}
}
