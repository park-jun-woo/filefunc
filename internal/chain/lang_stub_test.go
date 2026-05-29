//ff:type feature=chain type=model
//ff:what test: langStub — embeds GoFile but reports a configurable lang for dispatch coverage
package chain

import "github.com/park-jun-woo/filefunc/internal/model"

type langStub struct {
	*model.GoFile
	lang string
}
