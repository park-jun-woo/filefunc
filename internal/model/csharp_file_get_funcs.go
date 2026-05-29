//ff:func feature=parse type=model control=sequence
//ff:what CSharpFile의 함수 목록(로컬 함수)을 반환하는 SourceFile 구현 메서드
package model

// GetFuncs returns the list of local function names.
func (cf *CSharpFile) GetFuncs() []string { return cf.Funcs }
