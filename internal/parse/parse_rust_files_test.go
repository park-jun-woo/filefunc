//ff:func feature=parse type=util control=sequence
//ff:what test: TestParseRustFiles
package parse

import "testing"

func TestParseRustFiles(t *testing.T) {
	if res, err := ParseRustFiles(nil); err != nil || res != nil {
		t.Errorf("ParseRustFiles(nil) = %v, %v; want nil, nil", res, err)
	}

	files, err := ParseRustFiles([]string{"testdata/calculator.rs"})
	if err != nil {
		t.Fatalf("ParseRustFiles failed: %v", err)
	}
	if len(files) != 1 {
		t.Fatalf("len(files) = %d, want 1", len(files))
	}
	if len(files[0].Types) == 0 {
		t.Errorf("files[0].Types = %v, want non-empty", files[0].Types)
	}

	multi, err := ParseRustFiles([]string{"testdata/calculator.rs", "testdata/annotated.rs"})
	if err != nil {
		t.Fatalf("ParseRustFiles multi failed: %v", err)
	}
	if len(multi) != 2 {
		t.Fatalf("len(multi) = %d, want 2", len(multi))
	}
	if multi[0] == nil || multi[1] == nil {
		t.Fatal("multi entries must be non-nil")
	}

	if _, err := ParseRustFiles([]string{"testdata/calculator.rs", "testdata/does_not_exist.rs"}); err == nil {
		t.Error("expected error for missing file")
	}
}
