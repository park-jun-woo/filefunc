//ff:func feature=parse type=util control=iteration dimension=1
//ff:what test: TestParsePythonFilesFakeInterpreter
package parse

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParsePythonFilesFakeInterpreter(t *testing.T) {
	cases := map[string]string{
		"exit_error": "#!/bin/sh\necho boom >&2\nexit 3\n",
		"bad_json":   "#!/bin/sh\necho not-json\n",
	}
	for name, script := range cases {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "python3"), []byte(script), 0755); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", dir)
			if _, err := ParsePythonFiles([]string{"testdata/simple_func.py"}); err == nil {
				t.Errorf("%s: expected error", name)
			}
		})
	}
}
