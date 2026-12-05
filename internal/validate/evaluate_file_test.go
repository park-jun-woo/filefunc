//ff:func feature=validate type=util control=sequence
//ff:what test: TestEvaluateFile
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestEvaluateFile(t *testing.T) {
	// file with two top-level funcs → F1 violation
	multi := &model.GoFile{Path: "multi.go", Funcs: []string{"a", "b"}}
	violations := evaluateFile(multi, nil, &ValidateGround{File: multi})
	if len(violations) == 0 {
		t.Errorf("expected at least one violation for multi-func file, got none")
	}
	// the first collected violation must carry the file path it was raised for
	if len(violations) > 0 && violations[0].File != "multi.go" {
		t.Errorf("violation File = %q, want multi.go", violations[0].File)
	}

	// const-only file (no funcs, no types) → exempt, no violations
	constOnly := &model.GoFile{Path: "const_only.go", Vars: []string{"X"}}
	if got := evaluateFile(constOnly, nil, &ValidateGround{File: constOnly}); len(got) != 0 {
		t.Errorf("expected no violations for const-only file, got %v", got)
	}

	// deep nesting file → Q1 depth violation
	deep := &model.GoFile{Path: "deep.go", Funcs: []string{"f"}, MaxDepth: 5,
		Annotation: &model.Annotation{Func: map[string]string{
			"feature": "validate", "type": "rule", "control": "sequence",
		}}}
	if got := evaluateFile(deep, nil, &ValidateGround{File: deep}); len(got) == 0 {
		t.Errorf("expected violations for deep nesting file, got none")
	}

	// nil ground → rule panics inside the engine → single EVAL violation
	got := evaluateFile(multi, nil, nil)
	if len(got) != 1 || got[0].Rule != "EVAL" || got[0].File != "multi.go" {
		t.Errorf("nil ground: expected one EVAL violation for multi.go, got %v", got)
	}
}
