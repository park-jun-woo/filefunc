//ff:func feature=parse type=model control=sequence
//ff:what JavaFile의 패키지명을 반환하는 SourceFile 구현 메서드
package model

// GetPackage returns the package name.
func (jf *JavaFile) GetPackage() string { return jf.Module }
