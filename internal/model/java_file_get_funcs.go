//ff:func feature=parse type=model control=sequence
//ff:what JavaFile의 함수 목록을 반환하는 SourceFile 구현 메서드
package model

// GetFuncs returns the list of local function names.
func (jf *JavaFile) GetFuncs() []string { return jf.Funcs }
