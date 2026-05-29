//ff:func feature=parse type=util control=iteration dimension=1
//ff:what test: TestIsNextTSTopLevel
package parse

import "testing"

func TestIsNextTSTopLevel(t *testing.T) {
	cases := map[string]bool{
		"":                       false,
		"function foo() {":       true,
		"class Bar {":            true,
		"export class Baz {":     true,
		"interface I {":          true,
		"export interface J {":   true,
		"type T = string":        true,
		"export type U = number": true,
		"export default x":       true,
		"    return 1":           false,
	}
	for line, want := range cases {
		if got := isNextTSTopLevel(line); got != want {
			t.Errorf("isNextTSTopLevel(%q) = %v, want %v", line, got, want)
		}
	}
}
