//ff:func feature=validate type=util control=sequence
//ff:what test: TestValidateCodebook
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestValidateCodebook(t *testing.T) {
	// empty codebook → at least a C1 violation
	expectViolation(t,
		ValidateCodebook(&model.Codebook{}, "testdata/does_not_exist.yaml"), "C1")

	// duplicate key in file → C2 violation
	expectViolation(t,
		ValidateCodebook(&model.Codebook{
			Required: map[string]map[string]string{"feature": {"validate": "검증"}},
		}, "testdata/codebook_duplicate_key.yaml"), "C2")

	// valid in-memory codebook + unreadable path → no violation
	ok := &model.Codebook{
		Required: map[string]map[string]string{"feature": {"validate": "검증"}},
	}
	expectNoViolation(t,
		ValidateCodebook(ok, "testdata/does_not_exist.yaml"))
}
