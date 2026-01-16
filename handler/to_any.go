package handler

//
//import "golang.org/x/text/language"
//
//type ToAny[Error error] struct {
//	handler HandlerT[Error]
//}
//
//func NewToAny[Error error](t HandlerT[Error]) *ToAny[Error] {
//	return &ToAny[Error]{
//		handler: t,
//	}
//}
//
//func (this *ToAny[Error]) Handle(err error, lang language.Tag, subHandlers []Handler) (any, error) {
//
//	e, ok := err.(Error)
//	if !ok {
//		return nil, err
//	}
//
//	return this.handler.Handle(e, lang, subHandlers)
//}
