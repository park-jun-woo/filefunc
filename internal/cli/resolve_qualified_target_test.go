//ff:func feature=cli type=util control=sequence
//ff:what test: TestResolveQualifiedTarget
package cli

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/chain"
)

func TestResolveQualifiedTarget(t *testing.T) {
	g := &chain.CallGraph{
		Children: map[string][]string{"pkg.Foo": {}},
		Parents:  map[string][]string{"pkg.Bar": {}},
	}

	// found in Children
	if got, err := resolveQualifiedTarget(g, "pkg.Foo"); err != nil || got != "pkg.Foo" {
		t.Errorf("children = (%q, %v), want pkg.Foo", got, err)
	}

	// found in Parents only
	if got, err := resolveQualifiedTarget(g, "pkg.Bar"); err != nil || got != "pkg.Bar" {
		t.Errorf("parents = (%q, %v), want pkg.Bar", got, err)
	}

	// not found → error
	if _, err := resolveQualifiedTarget(g, "pkg.Nope"); err == nil {
		t.Error("expected error for missing target")
	}
}
