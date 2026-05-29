//ff:func feature=chain type=util control=sequence
//ff:what test: langStub.GetLang — returns the configured lang string
package chain

func (s langStub) GetLang() string { return s.lang }
