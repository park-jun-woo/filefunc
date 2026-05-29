//ff:func feature=cli type=model control=sequence
//ff:what test: fakeLlmProvider.Generate — returns the canned response and error
package cli

func (f fakeLlmProvider) Generate(prompt string) (string, error) {
	return f.response, f.err
}
