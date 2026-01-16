package handler

//import "github.com/aeralia/errors/errors"
//
//type As[Error error, Result any] struct {
//	HandlerT func(Error, []HandlerT[Result]) (Result, bool)
//}
//
//func NewAs[Error error, Result any](handler func(Error, []HandlerT[Result]) (Result, bool)) *As[Error, Result] {
//	return &As[Error, Result]{
//		HandlerT: handler,
//	}
//}
//
//func (this *As[Error, Result]) HandleT(err error, handlers []HandlerT[Result]) (result Result, _ bool) {
//
//	asserted, ok := errors.As[Error](err)
//	if ok {
//		return this.HandlerT(asserted, handlers)
//	}
//
//	return
//
//}
