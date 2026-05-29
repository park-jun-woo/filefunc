//ff:func feature=parse type=util control=iteration dimension=1
//ff:what test: TestReceiverTypeName
package parse

import (
	"go/ast"
	"testing"
)

func TestReceiverTypeName(t *testing.T) {
	ident := &ast.Ident{Name: "Server"}
	tests := []struct {
		name string
		recv *ast.FieldList
		want string
	}{
		{"nil", nil, ""},
		{"empty", &ast.FieldList{}, ""},
		{"value receiver", &ast.FieldList{List: []*ast.Field{{Type: ident}}}, "Server"},
		{"pointer receiver", &ast.FieldList{List: []*ast.Field{{Type: &ast.StarExpr{X: ident}}}}, "Server"},
		{"non-ident", &ast.FieldList{List: []*ast.Field{{Type: &ast.SelectorExpr{X: ident, Sel: &ast.Ident{Name: "T"}}}}}, ""},
	}
	for _, tt := range tests {
		got := ReceiverTypeName(tt.recv)
		if got != tt.want {
			t.Errorf("ReceiverTypeName(%s) = %q, want %q", tt.name, got, tt.want)
		}
	}
}
