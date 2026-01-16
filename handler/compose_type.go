package handler

import "golang.org/x/text/language"

type ComposeHandler[Error error] struct {
	HandlerT[Error]
	//Handler func(Error, []Handler) (Result, bool)
}

//func NewType[Error error, Result any](
//	handler func(Error, []Handler) (Result, bool),
//) *ComposeHandler[Error, Result] {
//
//	return &ComposeHandler[Error, Result]{
//		Handler: handler,
//	}
//}

func (this *ComposeHandler[Error]) Handle(
	err error,
	lang language.Tag,
	handlers []Handler,

) (result any, _ bool) {

	asserted, ok := err.(Error)
	if ok {
		return this.HandlerT.HandleT(asserted, lang, handlers)
	}

	return

}
