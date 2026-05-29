//ff:func feature=chain type=util control=sequence
//ff:what test: TestParseMetaFlags
package chain

import (
	"reflect"
	"testing"
)

func TestParseMetaFlags(t *testing.T) {
	if got := ParseMetaFlags(""); got != nil {
		t.Errorf("empty should be nil, got %v", got)
	}

	all := map[string]bool{"meta": true, "what": true, "why": true, "checked": true}
	if got := ParseMetaFlags("all"); !reflect.DeepEqual(got, all) {
		t.Errorf("all = %v", got)
	}

	got := ParseMetaFlags("what, why")
	want := map[string]bool{"what": true, "why": true}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("csv = %v, want %v", got, want)
	}
}
