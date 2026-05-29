//ff:func feature=validate type=util control=sequence
//ff:what test: TestExtractFileErrors
package validate

import "testing"

func TestExtractFileErrors(t *testing.T) {
	r := eslintFileResult{
		FilePath: "x.ts",
		Messages: []eslintMessage{
			{RuleID: "no-unused", Message: "unused var", Severity: 2},
			{RuleID: "", Message: "blank rule", Severity: 2},
			{RuleID: "warn-rule", Message: "just a warning", Severity: 1},
		},
	}
	violations := extractFileErrors(r)
	if len(violations) != 2 {
		t.Fatalf("expected 2 violations (severity 2 only), got %d (%v)", len(violations), violations)
	}
	if violations[0].Rule != "N4" || violations[0].Level != "ERROR" {
		t.Errorf("unexpected violation fields: %+v", violations[0])
	}
	if violations[0].Message != "eslint no-unused: unused var" {
		t.Errorf("unexpected message: %q", violations[0].Message)
	}
	// empty ruleID → "unknown"
	if violations[1].Message != "eslint unknown: blank rule" {
		t.Errorf("expected unknown ruleID fallback, got %q", violations[1].Message)
	}

	// no error-severity messages → nil
	if got := extractFileErrors(eslintFileResult{FilePath: "y.ts"}); got != nil {
		t.Errorf("expected nil for no messages, got %v", got)
	}
}
