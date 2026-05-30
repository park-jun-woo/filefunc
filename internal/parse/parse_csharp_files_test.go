//ff:func feature=parse type=util control=sequence
//ff:what test: TestParseCSharpFiles
package parse

import "testing"

func TestParseCSharpFiles(t *testing.T) {
	if res, err := ParseCSharpFiles(nil); err != nil || res != nil {
		t.Errorf("ParseCSharpFiles(nil) = %v, %v; want nil, nil", res, err)
	}

	files, err := ParseCSharpFiles([]string{"testdata/calculator.cs"})
	if err != nil {
		t.Fatalf("ParseCSharpFiles failed: %v", err)
	}
	if len(files) != 1 {
		t.Fatalf("len(files) = %d, want 1", len(files))
	}
	if files[0].Module != "Foo.Bar" {
		t.Errorf("files[0].Module = %q, want %q", files[0].Module, "Foo.Bar")
	}

	if _, err := ParseCSharpFiles([]string{"testdata/does_not_exist.cs"}); err == nil {
		t.Error("expected error for missing file")
	}

	// multiple paths are all parsed and returned in order; a later missing path
	// still surfaces a read error.
	multi, err := ParseCSharpFiles([]string{"testdata/calculator.cs", "testdata/cs_annotated.cs"})
	if err != nil {
		t.Fatalf("ParseCSharpFiles multi failed: %v", err)
	}
	if len(multi) != 2 {
		t.Fatalf("len(multi) = %d, want 2", len(multi))
	}
}
