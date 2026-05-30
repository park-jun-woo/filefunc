//ff:func feature=parse type=util control=sequence
//ff:what test: TestDetectControlJava
package parse

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/parse/tsitter"
)

func TestDetectControlJava(t *testing.T) {
	jl := tsitter.JavaLanguage()

	parse := func(body string) *struct {
		c string
		l bool
		s bool
	} {
		src := []byte("class C {\n  void m() {\n" + body + "\n  }\n}\n")
		tree, err := tsitter.ParseSource(src, jl)
		if err != nil {
			t.Fatalf("ParseSource: %v", err)
		}
		fn := firstJavaFuncNode(tree.RootNode(), jl)
		c, l, s := detectControlJava(fn)
		return &struct {
			c string
			l bool
			s bool
		}{c, l, s}
	}

	if r := parse("    for (int i=0;i<1;i++) {}"); r.c != "iteration" || !r.l {
		t.Errorf("for: got %+v", r)
	}
	if r := parse("    switch (1) { default: break; }"); r.c != "selection" || !r.s {
		t.Errorf("switch: got %+v", r)
	}
	if r := parse("    int x = 1;"); r.c != "sequence" || r.l || r.s {
		t.Errorf("sequence: got %+v", r)
	}

	// nil func node
	if c, l, s := detectControlJava(nil); c != "sequence" || l || s {
		t.Errorf("nil: got %q %v %v", c, l, s)
	}

	// abstract method has no body field → sequence with no loop/switch
	atree, err := tsitter.ParseSource([]byte("interface I {\n  void m();\n}\n"), jl)
	if err != nil {
		t.Fatalf("ParseSource: %v", err)
	}
	if c, l, s := detectControlJava(firstJavaFuncNode(atree.RootNode(), jl)); c != "sequence" || l || s {
		t.Errorf("no-body: got %q %v %v", c, l, s)
	}
}
