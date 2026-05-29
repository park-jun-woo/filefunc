//ff:func feature=parse type=model control=sequence
//ff:what RustFile의 메서드 목록(impl/trait 내부 함수)을 반환하는 SourceFile 구현 메서드
package model

// GetMethods returns the list of method names (functions inside impl/trait blocks).
func (rf *RustFile) GetMethods() []string { return rf.Methods }
