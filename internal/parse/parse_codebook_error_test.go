//ff:func feature=parse type=util control=sequence
//ff:what test: TestParseCodebookError
package parse

import (
	"testing"
)

func TestParseCodebookError(t *testing.T) {
	// missing file -> ReadFile error
	if _, err := ParseCodebook("testdata/does_not_exist.yaml"); err == nil {
		t.Error("expected error for missing codebook file")
	}

	// invalid yaml -> Unmarshal error
	dir := t.TempDir()
	bad := dir + "/bad.yaml"
	if err := writeTestFile(bad, "required: [this is: not, a: map\n"); err != nil {
		t.Fatal(err)
	}
	if _, err := ParseCodebook(bad); err == nil {
		t.Error("expected error for malformed yaml")
	}
}
