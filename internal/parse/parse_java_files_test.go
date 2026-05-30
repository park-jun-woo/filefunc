//ff:func feature=parse type=util control=sequence
//ff:what test: TestParseJavaFiles
package parse

import "testing"

func TestParseJavaFiles(t *testing.T) {
	if res, err := ParseJavaFiles(nil); err != nil || res != nil {
		t.Errorf("ParseJavaFiles(nil) = %v, %v; want nil, nil", res, err)
	}

	files, err := ParseJavaFiles([]string{"testdata/Calculator.java"})
	if err != nil {
		t.Fatalf("ParseJavaFiles failed: %v", err)
	}
	if len(files) != 1 {
		t.Fatalf("len(files) = %d, want 1", len(files))
	}
	if files[0].Module != "com.example.foo" {
		t.Errorf("files[0].Module = %q, want %q", files[0].Module, "com.example.foo")
	}

	if _, err := ParseJavaFiles([]string{"testdata/does_not_exist.java"}); err == nil {
		t.Error("expected error for missing file")
	}

	// multiple paths are all parsed and returned in order.
	multi, err := ParseJavaFiles([]string{"testdata/Calculator.java", "testdata/Calculator.java"})
	if err != nil {
		t.Fatalf("ParseJavaFiles multi failed: %v", err)
	}
	if len(multi) != 2 {
		t.Fatalf("len(multi) = %d, want 2", len(multi))
	}
}
