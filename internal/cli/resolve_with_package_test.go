//ff:func feature=cli type=util control=sequence
//ff:what test: TestResolveWithPackage
package cli

import "testing"

func TestResolveWithPackage(t *testing.T) {
	matches := []string{"foo.Run", "bar.Run"}

	// match found in requested package
	if got, err := resolveWithPackage(matches, "Run", "bar"); err != nil || got != "bar.Run" {
		t.Errorf("found = (%q, %v), want bar.Run", got, err)
	}

	// first match wins when package matches
	if got, err := resolveWithPackage(matches, "Run", "foo"); err != nil || got != "foo.Run" {
		t.Errorf("found = (%q, %v), want foo.Run", got, err)
	}

	// no match in requested package → error
	if _, err := resolveWithPackage(matches, "Run", "baz"); err == nil {
		t.Error("expected error for missing package")
	}
}
