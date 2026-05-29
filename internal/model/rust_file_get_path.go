//ff:func feature=parse type=model control=sequence
//ff:what RustFile의 파일 경로를 반환하는 SourceFile 구현 메서드
package model

// GetPath returns the file path.
func (rf *RustFile) GetPath() string { return rf.Path }
