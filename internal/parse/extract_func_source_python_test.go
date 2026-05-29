//ff:func feature=parse type=util control=sequence
//ff:what test: TestExtractFuncSourcePython
package parse

import (
	"strings"
	"testing"
)

func TestExtractFuncSourcePython(t *testing.T) {
	got, err := ExtractFuncSourcePython("testdata/simple_func.py")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasPrefix(got, "def greet(name):") || !strings.Contains(got, "Hello") {
		t.Errorf("ExtractFuncSourcePython = %q, want greet body", got)
	}

	empty, err := ExtractFuncSourcePython("testdata/empty.py")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if empty != "" {
		t.Errorf("ExtractFuncSourcePython(empty) = %q, want empty", empty)
	}

	if _, err := ExtractFuncSourcePython("testdata/does_not_exist.py"); err == nil {
		t.Errorf("expected error for missing file")
	}

	dir := t.TempDir()
	longLine := strings.Repeat("x", 70*1024)
	tooLong := dir + "/too_long.py"
	if err := writeTestFile(tooLong, "def greet(name):\n    "+longLine+"\n"); err != nil {
		t.Fatal(err)
	}
	if _, err := ExtractFuncSourcePython(tooLong); err == nil {
		t.Errorf("expected scanner error for over-long body line")
	}
}
