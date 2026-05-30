//ff:func feature=parse type=util control=sequence
//ff:what test: TestDetectControlCSharp
package parse

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/parse/tsitter"
)

func TestDetectControlCSharp(t *testing.T) {
	cl := tsitter.CSharpLanguage()

	parse := func(body string) (string, bool, bool) {
		src := []byte("class C {\n  void M() {\n" + body + "\n  }\n}\n")
		tree, err := tsitter.ParseSource(src, cl)
		if err != nil {
			t.Fatalf("ParseSource: %v", err)
		}
		return detectControlCSharp(firstCSharpFuncNode(tree.RootNode(), cl))
	}

	if c, l, _ := parse("    for (int i=0;i<1;i++) {}"); c != "iteration" || !l {
		t.Errorf("for: %q loop=%v", c, l)
	}
	if c, _, s := parse("    switch (1) { default: break; }"); c != "selection" || !s {
		t.Errorf("switch: %q switch=%v", c, s)
	}
	if c, l, s := parse("    int x = 1;"); c != "sequence" || l || s {
		t.Errorf("sequence: %q %v %v", c, l, s)
	}

	// nil func node
	if c, l, s := detectControlCSharp(nil); c != "sequence" || l || s {
		t.Errorf("nil: %q %v %v", c, l, s)
	}

	// abstract method has no body field → sequence with no loop/switch
	atree, err := tsitter.ParseSource([]byte("abstract class C {\n  public abstract void M();\n}\n"), cl)
	if err != nil {
		t.Fatalf("ParseSource: %v", err)
	}
	if c, l, s := detectControlCSharp(firstCSharpFuncNode(atree.RootNode(), cl)); c != "sequence" || l || s {
		t.Errorf("no-body: %q %v %v", c, l, s)
	}
}
