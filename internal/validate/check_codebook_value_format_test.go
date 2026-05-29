//ff:func feature=validate type=util control=iteration dimension=1
//ff:what test: TestCheckCodebookValueFormat
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestCheckCodebookValueFormat(t *testing.T) {
	// bad value in required + bad value in optional → C3 violations
	cb := &model.Codebook{
		Required: map[string]map[string]string{
			"feature": {"Bad_Value": ""},
		},
		Optional: map[string]map[string]string{
			"pattern": {"AlsoBad": ""},
		},
	}
	v := CheckCodebookValueFormat(cb)
	if len(v) != 2 {
		t.Fatalf("expected 2 violations, got %d: %v", len(v), v)
	}
	for _, vv := range v {
		if vv.Rule != "C3" {
			t.Errorf("expected C3, got %s", vv.Rule)
		}
	}

	// all valid → no violation
	ok := &model.Codebook{
		Required: map[string]map[string]string{"feature": {"validate": ""}},
		Optional: map[string]map[string]string{"pattern": {"rule-registry": ""}},
	}
	if got := CheckCodebookValueFormat(ok); len(got) != 0 {
		t.Errorf("valid: expected none, got %v", got)
	}
}
