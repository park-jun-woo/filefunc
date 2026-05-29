//ff:type feature=parse type=model
//ff:what Rust 소스 파일의 파싱된 구조를 담는 구조체
package model

// RustFile holds the parsed structure of a single Rust source file.
type RustFile struct {
	Path              string
	Module            string
	Funcs             []string
	Types             []string
	Methods           []string
	Vars              []string
	Annotation        *Annotation
	Lines             int
	MaxDepth          int
	IsTest            bool
	Control           string
	HasLoopAtDepth1   bool
	HasSwitchAtDepth1 bool
	FuncLines         map[string]int
	Q4Violations      []Q4Result
	Calls             []string
	BodyHash          string
}
