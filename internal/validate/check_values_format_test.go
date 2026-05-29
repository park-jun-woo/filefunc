//ff:func feature=validate type=util control=iteration dimension=1
//ff:what test: TestCheckValuesFormat
package validate

import "testing"

func TestCheckValuesFormat(t *testing.T) {
	// all valid keys → no violations
	valid := map[string]string{"validate": "", "chain-func": "", "a1": ""}
	if v := CheckValuesFormat("feature", valid); len(v) != 0 {
		t.Errorf("expected no violations for valid keys, got %v", v)
	}

	// invalid keys (uppercase, leading digit, underscore) → C3 violations
	invalid := map[string]string{"Validate": "", "1bad": "", "under_score": ""}
	got := CheckValuesFormat("feature", invalid)
	if len(got) != 3 {
		t.Fatalf("expected 3 violations, got %d: %v", len(got), got)
	}
	for _, viol := range got {
		if viol.Rule != "C3" || viol.Level != "ERROR" {
			t.Errorf("expected C3 ERROR, got %v", viol)
		}
	}
}
