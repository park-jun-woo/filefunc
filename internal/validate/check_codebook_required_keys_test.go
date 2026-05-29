//ff:func feature=validate type=util control=sequence
//ff:what test: TestCheckCodebookRequiredKeys
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestCheckCodebookRequiredKeys(t *testing.T) {
	// empty required section → C1 violation
	empty := &model.Codebook{}
	v := CheckCodebookRequiredKeys(empty)
	if len(v) != 1 || v[0].Rule != "C1" {
		t.Fatalf("empty: expected C1, got %v", v)
	}

	// key with no values → C1 violation
	noVals := &model.Codebook{
		Required: map[string]map[string]string{"feature": {}},
	}
	nv := CheckCodebookRequiredKeys(noVals)
	if len(nv) != 1 || nv[0].Rule != "C1" {
		t.Fatalf("no-values: expected C1, got %v", nv)
	}

	// valid required section → no violation
	ok := &model.Codebook{
		Required: map[string]map[string]string{"feature": {"validate": "desc"}},
	}
	if got := CheckCodebookRequiredKeys(ok); len(got) != 0 {
		t.Errorf("valid: expected none, got %v", got)
	}
}
