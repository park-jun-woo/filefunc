//ff:func feature=report type=util control=sequence
//ff:what test: TestFormatText
package report

import (
	"bytes"
	"strings"
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestFormatText(t *testing.T) {
	// empty → "No violations found."
	var buf bytes.Buffer
	FormatText(&buf, nil)
	if !strings.Contains(buf.String(), "No violations found.") {
		t.Errorf("empty: got %q", buf.String())
	}

	// non-empty → lines + count footer
	var buf2 bytes.Buffer
	vs := []model.Violation{
		{File: "a.go", Rule: "F1", Level: "ERROR", Message: "too many funcs"},
		{File: "b.go", Rule: "Q1", Level: "WARNING", Message: "deep nesting"},
	}
	FormatText(&buf2, vs)
	out := buf2.String()
	if !strings.Contains(out, "[ERROR] F1: too many funcs (a.go)") {
		t.Errorf("missing F1 line, got:\n%s", out)
	}
	if !strings.Contains(out, "[WARNING] Q1: deep nesting (b.go)") {
		t.Errorf("missing Q1 line, got:\n%s", out)
	}
	if !strings.Contains(out, "2 violation(s) found.") {
		t.Errorf("missing count, got:\n%s", out)
	}
}
