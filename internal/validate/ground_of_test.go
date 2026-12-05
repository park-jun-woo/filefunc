//ff:func feature=validate type=util control=sequence
//ff:what test: TestGroundOf
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

func TestGroundOf(t *testing.T) {
	// ground bound through groundInput → the stored *ValidateGround
	want := &ValidateGround{File: &model.GoFile{Path: "x.go"}}
	ctx := toulmin.NewContext()
	ctx.Set("ground", want)
	if got := groundOf(ctx, toulmin.Specs{groundInput()}); got != want {
		t.Errorf("groundOf = %p, want %p", got, want)
	}

	// no ground input in specs → wiring bug panics
	defer func() {
		if recover() == nil {
			t.Error("groundOf without ground input: expected panic")
		}
	}()
	groundOf(ctx, nil)
}
