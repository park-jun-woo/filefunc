//ff:func feature=validate type=util control=sequence
//ff:what test: TestCheckCodebookDuplicates
package validate

import "testing"

func TestCheckCodebookDuplicates(t *testing.T) {
	// duplicate key → C2 violation
	expectViolation(t,
		CheckCodebookDuplicates("testdata/codebook_duplicate_key.yaml"), "C2")

	// no duplicate keys → no violation
	expectNoViolation(t,
		CheckCodebookDuplicates("testdata/codebook_no_description.yaml"))

	// unreadable file → nil
	if got := CheckCodebookDuplicates("testdata/does_not_exist.yaml"); got != nil {
		t.Errorf("missing file: expected nil, got %v", got)
	}
}
