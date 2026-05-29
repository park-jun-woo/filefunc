//ff:func feature=validate type=util control=sequence
//ff:what test: TestFindDuplicateKeys
package validate

import "testing"

func TestFindDuplicateKeys(t *testing.T) {
	// no duplicates
	clean := "required:\n  feature:\n    validate: x\n    chain: y\n"
	if got := FindDuplicateKeys(clean); len(got) != 0 {
		t.Errorf("expected no duplicates, got %v", got)
	}

	// duplicate key within a section (indent 4)
	dup := "required:\n  feature:\n    validate: x\n    validate: y\n"
	violations := FindDuplicateKeys(dup)
	if len(violations) != 1 {
		t.Fatalf("expected 1 duplicate, got %d (%v)", len(violations), violations)
	}
	if violations[0].Rule != "C2" {
		t.Errorf("expected rule C2, got %q", violations[0].Rule)
	}

	// comments and blank lines ignored
	withComments := "required:\n  feature:\n    # comment\n\n    validate: x\n"
	if got := FindDuplicateKeys(withComments); len(got) != 0 {
		t.Errorf("expected no duplicates with comments, got %v", got)
	}
}
