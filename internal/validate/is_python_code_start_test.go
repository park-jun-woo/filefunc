//ff:func feature=validate type=util control=iteration dimension=1
//ff:what test: TestIsPythonCodeStart
package validate

import "testing"

func TestIsPythonCodeStart(t *testing.T) {
	starts := []string{
		"import os",
		"from x import y",
		"def foo():",
		"class Bar:",
		"async def baz():",
		"async class Qux:",
	}
	for _, line := range starts {
		if !isPythonCodeStart(line) {
			t.Errorf("expected code start for %q", line)
		}
	}

	notStarts := []string{"", "# comment", "x = 1", "    def nested():"}
	for _, line := range notStarts {
		if isPythonCodeStart(line) {
			t.Errorf("expected not code start for %q", line)
		}
	}
}
