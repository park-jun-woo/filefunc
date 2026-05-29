//ff:func feature=parse type=model control=sequence
//ff:what RustFile의 함수 목록(자유 함수)을 반환하는 SourceFile 구현 메서드
package model

// GetFuncs returns the list of free (top-level) function names.
func (rf *RustFile) GetFuncs() []string { return rf.Funcs }
