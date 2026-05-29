//ff:func feature=cli type=util control=sequence
//ff:what test: TestResolveTarget
package cli

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/chain"
)

func TestResolveTarget(t *testing.T) {
	g := &chain.CallGraph{
		Children: map[string][]string{
			"pkga.Foo": {},
			"pkgb.Foo": {},
			"pkga.Solo": {},
		},
		Parents: map[string][]string{},
	}

	// qualified target (contains ".") → delegates to resolveQualifiedTarget
	if got, err := resolveTarget(g, "pkga.Foo", ""); err != nil || got != "pkga.Foo" {
		t.Errorf("qualified = (%q, %v), want pkga.Foo", got, err)
	}

	// no matches → error
	if _, err := resolveTarget(g, "Nope", ""); err == nil {
		t.Error("expected error for no matches")
	}

	// package specified → resolveWithPackage selects the right one
	if got, err := resolveTarget(g, "Foo", "pkgb"); err != nil || got != "pkgb.Foo" {
		t.Errorf("with package = (%q, %v), want pkgb.Foo", got, err)
	}

	// single match → returned directly
	if got, err := resolveTarget(g, "Solo", ""); err != nil || got != "pkga.Solo" {
		t.Errorf("single = (%q, %v), want pkga.Solo", got, err)
	}

	// multiple matches, no package → ambiguity error
	if _, err := resolveTarget(g, "Foo", ""); err == nil {
		t.Error("expected error for ambiguous match")
	}
}
