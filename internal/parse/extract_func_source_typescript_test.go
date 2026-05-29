//ff:func feature=parse type=util control=sequence
//ff:what test: TestExtractFuncSourceTypeScript
package parse

import (
	"strings"
	"testing"
)

func TestExtractFuncSourceTypeScript(t *testing.T) {
	got, err := ExtractFuncSourceTypeScript("testdata/simple_func.ts")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(got, "function greet") || !strings.Contains(got, "Hello") {
		t.Errorf("ExtractFuncSourceTypeScript = %q, want greet body", got)
	}

	empty, err := ExtractFuncSourceTypeScript("testdata/empty.ts")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if empty != "" {
		t.Errorf("ExtractFuncSourceTypeScript(empty) = %q, want empty", empty)
	}

	if _, err := ExtractFuncSourceTypeScript("testdata/does_not_exist.ts"); err == nil {
		t.Errorf("expected error for missing file")
	}

	dir := t.TempDir()
	longLine := strings.Repeat("x", 70*1024)
	tooLong := dir + "/too_long.ts"
	if err := writeTestFile(tooLong, "function greet(name: string) {\n    "+longLine+"\n}\n"); err != nil {
		t.Fatal(err)
	}
	if _, err := ExtractFuncSourceTypeScript(tooLong); err == nil {
		t.Errorf("expected scanner error for over-long body line")
	}
}
