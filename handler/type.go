package handler

//type reflectType[Error error, Result any] struct {
//	Handler func(Error, []Handler[Result]) (Result, bool)
//}
//
//func NewType[Error error, Result any](handler func(Error, []Handler[Result]) (Result, bool)) *reflectType[Error, Result] {
//	return &reflectType[Error, Result]{
//		Handler: handler,
//	}
//}
//
//func (this *reflectType[Error, Result]) Handle(err error, handlers []Handler[Result]) (result Result, _ bool) {
//
//	asserted, ok := err.(Error)
//	if ok {
//		return this.Handler(asserted, handlers)
//	}
//
//	return
//
//}
