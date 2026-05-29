//ff:func feature=parse type=model control=sequence
//ff:what RustFile의 모듈 경로를 반환하는 SourceFile 구현 메서드
package model

// GetPackage returns the module path.
func (rf *RustFile) GetPackage() string { return rf.Module }
