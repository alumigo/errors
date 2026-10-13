package message

//import (
//	"golang.org/x/text/language"
//)
//
//type Error[E error] struct {
//	ComposeHandler[E]
//}
//
//func NewError[E error]() *Error[E] {
//
//	result := &Error[E]{}
//	result.ComposeHandler.HandlerT = result
//	return result
//}
//
//func (this *Error[E]) HandleT(errs E, lang language.Tag, handlers []Handler) (any, bool) {
//
//	return errs.Error(), true
//
//}
