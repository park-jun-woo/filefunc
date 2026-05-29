//ff:func feature=parse type=model control=sequence
//ff:what CSharpFile의 네임스페이스명을 반환하는 SourceFile 구현 메서드
package model

// GetPackage returns the namespace name.
func (cf *CSharpFile) GetPackage() string { return cf.Module }
