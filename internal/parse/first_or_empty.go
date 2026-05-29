//ff:func feature=parse type=util control=sequence
//ff:what 문자열 슬라이스의 첫 요소를 반환, 비어 있으면 빈 문자열
package parse

// firstOrEmpty returns the first element of s, or "" if s is empty.
func firstOrEmpty(s []string) string {
	if len(s) == 0 {
		return ""
	}
	return s[0]
}
