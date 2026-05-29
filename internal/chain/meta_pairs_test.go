//ff:func feature=chain type=util control=sequence
//ff:what test: TestMetaPairs
package chain

import (
	"reflect"
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestMetaPairs(t *testing.T) {
	// Func map preferred, sorted by key
	fn := &model.Annotation{Func: map[string]string{"type": "rule", "feature": "validate"}}
	if got := metaPairs(fn); !reflect.DeepEqual(got, []string{"feature=validate", "type=rule"}) {
		t.Errorf("func pairs = %v", got)
	}

	// falls back to Type map when Func empty
	ty := &model.Annotation{Type: map[string]string{"feature": "model"}}
	if got := metaPairs(ty); !reflect.DeepEqual(got, []string{"feature=model"}) {
		t.Errorf("type pairs = %v", got)
	}

	// both empty → nil
	if got := metaPairs(&model.Annotation{}); got != nil {
		t.Errorf("expected nil, got %v", got)
	}
}
