//ff:func feature=validate type=util control=iteration dimension=1
//ff:what test: TestIsTypeScriptCodeStart
package validate

import "testing"

func TestIsTypeScriptCodeStart(t *testing.T) {
	starts := []string{
		"import x from 'y'",
		"export const a = 1",
		"class Foo {",
		"function bar() {",
		"const c = 1",
		"let d = 2",
		"var e = 3",
		"enum E {",
		"interface I {",
		"type T = number",
		"async function f() {",
	}
	for _, line := range starts {
		if !isTypeScriptCodeStart(line) {
			t.Errorf("expected code start for %q", line)
		}
	}

	notStarts := []string{"", "// comment", "  return x", "x = 1"}
	for _, line := range notStarts {
		if isTypeScriptCodeStart(line) {
			t.Errorf("expected not code start for %q", line)
		}
	}
}
