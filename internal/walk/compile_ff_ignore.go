//ff:func feature=parse type=parser control=iteration dimension=1
//ff:what .ffignore 패턴 줄 목록을 ignoreRule 목록으로 컴파일 (잘못된 패턴은 git처럼 아무것도 맞추지 않으므로 뺀다)
package walk

func compileFFIgnore(lines []string) []ignoreRule {
	var rules []ignoreRule
	for _, line := range lines {
		rule, ok := compileIgnoreRule(line)
		if !ok {
			continue
		}
		rules = append(rules, rule)
	}
	return rules
}
