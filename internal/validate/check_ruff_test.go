//ff:func feature=validate type=util control=iteration dimension=1
//ff:what test: TestCheckRuff
package validate

import (
	"os/exec"
	"testing"
)

func TestCheckRuff(t *testing.T) {
	if _, err := exec.LookPath("ruff"); err != nil {
		t.Skip("ruff not installed; skipping")
	}

	// empty paths → no violations
	if v := CheckRuff(nil); len(v) != 0 {
		t.Errorf("expected no violations for empty paths, got %d", len(v))
	}

	// clean file → no violations
	if v := CheckRuff([]string{"testdata/py_formatted.py"}); len(v) != 0 {
		t.Errorf("expected no violations for clean file, got %d", len(v))
	}

	// file with an unused import → N4 violation
	v := CheckRuff([]string{"testdata/py_ruff_violation.py"})
	if len(v) == 0 {
		t.Fatal("expected N4 violation for unused import, got none")
	}
	for _, viol := range v {
		if viol.Rule != "N4" {
			t.Errorf("expected rule N4, got %s", viol.Rule)
		}
	}

	// ruff not on PATH → single N4 ERROR ("not installed")
	t.Setenv("PATH", "")
	missing := CheckRuff([]string{"testdata/py_formatted.py"})
	if len(missing) != 1 || missing[0].Rule != "N4" || missing[0].Level != "ERROR" {
		t.Errorf("expected one N4 ERROR when ruff missing, got %v", missing)
	}
}
