//ff:func feature=validate type=util control=sequence
//ff:what test: TestCountField
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestCountField(t *testing.T) {
	sf := &model.GoFile{
		Funcs:   []string{"a", "b"},
		Types:   []string{"T"},
		Methods: []string{"r.m", "r.n", "r.o"},
	}

	if got := countField(sf, "Funcs"); got != 2 {
		t.Errorf("Funcs: got %d, want 2", got)
	}
	if got := countField(sf, "Types"); got != 1 {
		t.Errorf("Types: got %d, want 1", got)
	}
	if got := countField(sf, "Methods"); got != 3 {
		t.Errorf("Methods: got %d, want 3", got)
	}
	if got := countField(sf, "Unknown"); got != 0 {
		t.Errorf("Unknown: got %d, want 0", got)
	}
}
