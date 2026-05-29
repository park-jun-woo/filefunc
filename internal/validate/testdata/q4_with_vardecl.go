package testdata

// has a non-func top-level decl (var) plus a clean func — exercises the
// "not a FuncDecl → continue" branch in CheckControlBody.
var q4Marker = 1

func Q4WithVarDecl() {
	_ = q4Marker
}
