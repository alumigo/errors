package message

import "golang.org/x/text/language"

type ComposeHandler[Error error] struct {
	HandlerT[Error]
}

func (this *ComposeHandler[Error]) Handle(
	err error,
	lang language.Tag,
	handlers []Handler,
) (result any, _ bool, _ error) {

	asserted, ok := err.(Error)
	if ok {
		return this.HandlerT.HandleT(asserted, lang, handlers)
	}

	return
}
