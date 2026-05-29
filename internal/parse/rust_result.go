//ff:type feature=parse type=model
//ff:what tree-sitter Rust 추출 결과를 담는 중간 구조체 (build_rust_file 입력)
package parse

// RustResult is the intermediate extraction result produced by tree-sitter for
// a single Rust source file, before conversion to model.RustFile.
type RustResult struct {
	Path              string
	Module            string
	Funcs             []string
	Types             []string
	Methods           []string
	Vars              []string
	Lines             int
	MaxDepth          int
	Control           string
	HasLoopAtDepth1   bool
	HasSwitchAtDepth1 bool
	FuncLines         map[string]int
	Calls             []string
	Imports           []string
	IsTest            bool
	BodyHash          string
}
