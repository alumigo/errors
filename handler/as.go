package handler

//import "github.com/aeralia/errors/errors"
//
//type As[Error error, Result any] struct {
//	Handler func(Error, []Handler[Result]) (Result, bool)
//}
//
//func NewAs[Error error, Result any](handler func(Error, []Handler[Result]) (Result, bool)) *As[Error, Result] {
//	return &As[Error, Result]{
//		Handler: handler,
//	}
//}
//
//func (this *As[Error, Result]) Handle(err error, handlers []Handler[Result]) (result Result, _ bool) {
//
//	asserted, ok := errors.As[Error](err)
//	if ok {
//		return this.Handler(asserted, handlers)
//	}
//
//	return
//
//}
