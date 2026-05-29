//ff:func feature=cli type=util control=sequence
//ff:what test: TestFindMatchingFuncs
package cli

import (
	"reflect"
	"testing"

	"github.com/park-jun-woo/filefunc/internal/chain"
)

func TestFindMatchingFuncs(t *testing.T) {
	g := &chain.CallGraph{
		Children: map[string][]string{
			"pkga.Foo": {"pkga.Bar"},
			"pkgb.Foo": {},
			"pkga.Baz": {},
		},
		Parents: map[string][]string{
			"pkgc.Foo": {},
			"pkga.Foo": {}, // duplicate of Children entry, must dedup
		},
	}

	got := findMatchingFuncs(g, "Foo")
	want := []string{"pkga.Foo", "pkgb.Foo", "pkgc.Foo"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("findMatchingFuncs = %v, want %v", got, want)
	}

	// no match → nil/empty
	if got := findMatchingFuncs(g, "Nope"); len(got) != 0 {
		t.Errorf("no match = %v, want empty", got)
	}
}
