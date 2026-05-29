//ff:type feature=parse type=model
//ff:what tree-sitter Java 추출 결과를 담는 중간 구조체 (build_java_file 입력)
package parse

// JavaResult is the intermediate extraction result produced by tree-sitter
// for a single Java source file, before conversion to model.JavaFile.
type JavaResult struct {
	Path              string
	Module            string
	Funcs             []string
	Classes           []string
	Interfaces        []string
	Methods           []string
	Constructors      []string
	Vars              []string
	Lines             int
	MaxDepth          int
	Control           string
	HasLoopAtDepth1   bool
	HasSwitchAtDepth1 bool
	FuncLines         map[string]int
	Calls             []string
	Imports           []string
	BodyHash          string
}
