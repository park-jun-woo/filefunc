//ff:func feature=parse type=model control=sequence
//ff:what CSharpFile의 const 필드 목록을 반환하는 SourceFile 구현 메서드
package model

// GetVars returns the list of const field names.
func (cf *CSharpFile) GetVars() []string { return cf.Vars }
