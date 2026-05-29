//ff:type feature=cli type=model
//ff:what test: fakeLlmProvider — a stub llm.Provider returning a canned response/error
package cli

type fakeLlmProvider struct {
	response string
	err      error
}
