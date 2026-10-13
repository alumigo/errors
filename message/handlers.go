package message

//
//import (
//	"golang.org/x/text/language"
//)
//
//type Handlers []Handler
//
//func (this Handlers) Handle(err error, lang language.Tag, subHandlers []Handler) (any, bool) {
//
//	handlers := Merge(this, subHandlers)
//
//	for _, h := range this {
//
//		result, subErr := h.Handle(err, lang, handlers)
//		if subErr {
//			return result, true
//		}
//	}
//
//	return nil, false
//}
//
//func HandlersExclude[Exclude comparable](
//	exclude Exclude,
//	Handlers []Handler,
//	err error,
//	lang language.Tag,
//) (any, bool) {
//
//	//result := make([]handler.Handler, 0, len(Handlers))
//	var result any
//	for _, H := range Handlers {
//
//		asserted, ok := H.(Exclude)
//		if ok {
//			if asserted == exclude {
//				continue
//			}
//		}
//
//		result, ok = H.Handle(err, lang, Handlers)
//		if ok {
//			return result, true
//		}
//	}
//
//	return nil, false
//}
