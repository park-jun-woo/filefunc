//ff:func feature=parse type=util control=sequence
//ff:what test: TestParsePythonFileError
package parse

import "testing"

func TestParsePythonFileError(t *testing.T) {
	pf, err := ParsePythonFile("testdata/does_not_exist.py")
	if err == nil {
		t.Fatal("expected error for missing file")
	}
	if pf != nil {
		t.Errorf("expected nil PythonFile, got %+v", pf)
	}
}
