//ff:func feature=chain type=util control=sequence
//ff:what test: TestBuildFuncFileMap
package chain

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestBuildFuncFileMap(t *testing.T) {
	a := &model.GoFile{Package: "pkg", Funcs: []string{"DoA"}}
	b := &model.GoFile{Package: "pkg", Methods: []string{"Recv.Run"}, Types: []string{"Recv"}}
	m := BuildFuncFileMap([]model.SourceFile{a, b})

	if m["pkg.DoA"] != a {
		t.Errorf("func mapping wrong for pkg.DoA")
	}
	if m["pkg.Recv.Run"] != b {
		t.Errorf("method mapping wrong for pkg.Recv.Run")
	}
	if m["pkg.Recv"] != b {
		t.Errorf("type mapping wrong for pkg.Recv")
	}
	if len(m) != 3 {
		t.Errorf("expected 3 entries, got %d", len(m))
	}

	if got := BuildFuncFileMap(nil); len(got) != 0 {
		t.Errorf("nil input should yield empty map, got %d", len(got))
	}
}
