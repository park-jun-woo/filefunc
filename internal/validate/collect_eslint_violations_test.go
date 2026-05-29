//ff:func feature=validate type=util control=iteration dimension=1
//ff:what test: TestCollectESLintViolations
package validate

import "testing"

func TestCollectESLintViolations(t *testing.T) {
	// empty input → no violations
	if v := collectESLintViolations(nil); v != nil {
		t.Errorf("empty: expected nil, got %v", v)
	}

	results := []eslintFileResult{
		{
			FilePath: "a.ts",
			Messages: []eslintMessage{
				{RuleID: "no-unused", Message: "unused", Severity: 2},
				{RuleID: "warn-rule", Message: "warn", Severity: 1},
			},
		},
		{
			FilePath: "b.ts",
			Messages: []eslintMessage{
				{RuleID: "", Message: "syntax", Severity: 2},
			},
		},
	}

	got := collectESLintViolations(results)
	// two severity-2 messages across both files → two N4 violations
	if len(got) != 2 {
		t.Fatalf("expected 2 violations, got %d: %v", len(got), got)
	}
	for _, v := range got {
		if v.Rule != "N4" || v.Level != "ERROR" {
			t.Errorf("expected N4 ERROR, got %v", v)
		}
	}
}
