//ff:func feature=validate type=util control=sequence
//ff:what test: TestAllowedValues
package validate

import (
	"reflect"
	"sort"
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestAllowedValues(t *testing.T) {
	cb := &model.Codebook{
		Required: map[string]map[string]string{
			"feature": {"validate": "", "chain": ""},
		},
		Optional: map[string]map[string]string{
			"feature": {"context": ""},
		},
	}

	// combines required + optional for the key
	got := AllowedValues(cb, "feature")
	sort.Strings(got)
	want := []string{"chain", "context", "validate"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}

	// unknown key → nil
	if AllowedValues(cb, "nope") != nil {
		t.Error("unknown key: expected nil")
	}
}
