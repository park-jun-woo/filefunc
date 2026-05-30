//ff:func feature=parse type=util control=sequence
//ff:what test: TestParsePythonFiles
package parse

import "testing"

func TestParsePythonFiles(t *testing.T) {
	if res, err := ParsePythonFiles(nil); err != nil || res != nil {
		t.Errorf("ParsePythonFiles(nil) = %v, %v; want nil, nil", res, err)
	}

	files, err := ParsePythonFiles([]string{"testdata/simple_func.py", "testdata/with_class.py"})
	if err != nil {
		t.Fatalf("ParsePythonFiles failed: %v", err)
	}
	if len(files) != 2 {
		t.Fatalf("len(files) = %d, want 2", len(files))
	}
	if files[0].Funcs[0] != "greet" {
		t.Errorf("files[0].Funcs = %v, want [greet ...]", files[0].Funcs)
	}

	if _, err := ParsePythonFiles([]string{"testdata/does_not_exist.py"}); err == nil {
		t.Error("expected error for missing file")
	}

	t.Run("exec_failure", func(t *testing.T) {
		t.Setenv("PATH", "/nonexistent-path-for-test")
		if _, err := ParsePythonFiles([]string{"testdata/simple_func.py"}); err == nil {
			t.Error("expected error when python3 is unavailable")
		}
	})

	t.Run("tempdir_failure", func(t *testing.T) {
		t.Setenv("TMPDIR", "/nonexistent-dir-xyz/sub")
		if _, err := ParsePythonFiles([]string{"testdata/simple_func.py"}); err == nil {
			t.Error("expected error when temp dir cannot be created")
		}
	})
}
