//ff:func feature=validate type=util control=iteration dimension=1
//ff:what test: TestCheckWhen
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestCheckWhen(t *testing.T) {
	withFunc := &model.GoFile{Funcs: []string{"f"}}
	withType := &model.GoFile{Types: []string{"T"}}
	withInit := &model.GoFile{HasInit: true}
	iter := &model.GoFile{Annotation: &model.Annotation{Func: map[string]string{"control": "iteration"}}}
	empty := &model.GoFile{}

	cases := []struct {
		name string
		sf   model.SourceFile
		when string
		want bool
	}{
		{"HasFuncs true", withFunc, "HasFuncs", true},
		{"HasFuncs false", empty, "HasFuncs", false},
		{"HasTypes true", withType, "HasTypes", true},
		{"HasFuncOrType true", withType, "HasFuncOrType", true},
		{"HasFuncOrType false", empty, "HasFuncOrType", false},
		{"HasInit true", withInit, "HasInit", true},
		{"ControlIteration true", iter, "ControlIteration", true},
		{"ControlIteration nil ann", empty, "ControlIteration", false},
		{"unknown when", withFunc, "Nope", false},
	}
	for _, c := range cases {
		if got := checkWhen(c.sf, c.when); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
