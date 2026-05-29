//ff:func feature=parse type=model control=sequence
//ff:what RustFile의 const/static 변수 목록을 반환하는 SourceFile 구현 메서드
package model

// GetVars returns the list of const/static item names.
func (rf *RustFile) GetVars() []string { return rf.Vars }
