//ff:func feature=parse type=util control=iteration dimension=1
//ff:what test: TestIsNextPythonTopLevel
package parse

import "testing"

func TestIsNextPythonTopLevel(t *testing.T) {
	cases := map[string]bool{
		"def foo():":   true,
		"class Bar:":   true,
		"":             false,
		"    return 1": false,
		"x = 1":        false,
	}
	for line, want := range cases {
		if got := isNextPythonTopLevel(line); got != want {
			t.Errorf("isNextPythonTopLevel(%q) = %v, want %v", line, got, want)
		}
	}
}
