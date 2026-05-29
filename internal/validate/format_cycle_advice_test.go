//ff:func feature=validate type=util control=sequence
//ff:what test: TestFormatCycleAdvice
package validate

import (
	"strings"
	"testing"
)

func TestFormatCycleAdvice(t *testing.T) {
	cycle := []string{"pkg/a.py", "pkg/b.py", "pkg/c.py"}
	v := formatCycleAdvice(cycle)

	if v.Rule != "I1" || v.Level != "ERROR" {
		t.Errorf("unexpected rule/level: %+v", v)
	}
	if v.File != "pkg/a.py" {
		t.Errorf("expected File pkg/a.py, got %q", v.File)
	}
	if !strings.Contains(v.Message, "a.py -> b.py -> c.py -> a.py") {
		t.Errorf("cycle path missing/wrong in message: %q", v.Message)
	}
	// fix advice references first module's import moved inside last file
	if !strings.Contains(v.Message, "from .a import") {
		t.Errorf("expected import advice for module a, got %q", v.Message)
	}
	if !strings.Contains(v.Message, "in c.py") {
		t.Errorf("expected advice targeting last file c.py, got %q", v.Message)
	}
}
