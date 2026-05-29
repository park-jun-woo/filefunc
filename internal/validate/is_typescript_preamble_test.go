//ff:func feature=validate type=util control=iteration dimension=1
//ff:what test: TestIsTypeScriptPreamble
package validate

import "testing"

func TestIsTypeScriptPreamble(t *testing.T) {
	preambles := []string{
		"",
		"// comment",
		"//ff:func feature=validate",
		"/* block start",
		"* continuation",
		"*/",
	}
	for _, line := range preambles {
		if !isTypeScriptPreamble(line) {
			t.Errorf("expected preamble for %q", line)
		}
	}

	notPreambles := []string{"import x from 'y'", "const a = 1", "function f() {"}
	for _, line := range notPreambles {
		if isTypeScriptPreamble(line) {
			t.Errorf("expected not preamble for %q", line)
		}
	}
}
