//ff:func feature=parse type=model control=sequence
//ff:what RustFile의 타입 목록(struct/enum/trait/union/별칭)을 반환하는 SourceFile 구현 메서드
package model

// GetTypes returns the list of type names (struct/enum/trait/union/type alias).
func (rf *RustFile) GetTypes() []string { return rf.Types }
