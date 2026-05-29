//ff:func feature=parse type=util control=sequence
//ff:what test: TestBodyHash (동일 입력 동일 해시, 8자리)
package tsitter

import "testing"

func TestBodyHash(t *testing.T) {
	src := []byte("class C { void M() { int x = 1; } }")
	tree, err := ParseSource(src, JavaLanguage())
	if err != nil {
		t.Fatal(err)
	}
	methods, err := RunQuery("(method_declaration) @m", tree.RootNode(), JavaLanguage())
	if err != nil {
		t.Fatal(err)
	}
	if len(methods) != 1 {
		t.Fatalf("methods = %d, want 1", len(methods))
	}
	h1 := BodyHash(methods[0], src)
	h2 := BodyHash(methods[0], src)
	if h1 != h2 {
		t.Errorf("BodyHash not deterministic: %q vs %q", h1, h2)
	}
	if len(h1) != 8 {
		t.Errorf("BodyHash length = %d, want 8", len(h1))
	}
}
