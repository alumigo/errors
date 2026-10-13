package message

//import (
//	"github.com/alumigo/errors"
//
//	"golang.org/x/text/language"
//)
//
//type Unwrapper[E errors.Unwrapper] struct {
//	ComposeHandler[E]
//}
//
//func NewUnwrapper[E errors.Unwrapper]() *Unwrapper[E] {
//
//	result := &Unwrapper[E]{}
//	result.ComposeHandler = ComposeHandler[E]{
//		HandlerT: result,
//	}
//	return result
//}
//
//func (*Unwrapper[E]) HandleT(err E, lang language.Tag, subHandlers []Handler) (result any, ok bool) {
//
//	for _, handler := range subHandlers {
//
//		result, ok = handler.Handle(err.Unwrap(), lang, subHandlers)
//		if ok {
//			return
//		}
//	}
//
//	return
//}
