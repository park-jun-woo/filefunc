//ff:func feature=validate type=util control=sequence
//ff:what test: TestCheckCodebookDescription
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestCheckCodebookDescription(t *testing.T) {
	// missing description → C4 WARNING
	cb := &model.Codebook{
		Required: map[string]map[string]string{
			"feature": {"validate": "ok desc", "chain": ""},
		},
	}
	v := CheckCodebookDescription(cb)
	if len(v) != 1 || v[0].Rule != "C4" || v[0].Level != "WARNING" {
		t.Fatalf("expected 1 C4 WARNING, got %v", v)
	}

	// all descriptions present → no violation
	clean := &model.Codebook{
		Required: map[string]map[string]string{
			"feature": {"validate": "desc"},
		},
	}
	if got := CheckCodebookDescription(clean); len(got) != 0 {
		t.Errorf("clean: expected none, got %v", got)
	}
}
