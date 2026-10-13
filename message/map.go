package message

//
//import (
//	"fmt"
//
//	"github.com/alumigo/errors"
//	"golang.org/x/text/language"
//)
//
//type Map struct {
//	ComposeHandler[errors.Map]
//}
//
//func NewMap() *Map {
//
//	result := &Map{}
//
//	result.ComposeHandler = ComposeHandler[errors.Map]{
//		HandlerT: result,
//	}
//	return result
//}
//
//func (this *Map) HandleT(errs errors.Map, lang language.Tag, handlers []Handler) (any, bool) {
//
//	results := make(map[string]any, len(handlers))
//
//	for key, err := range errs {
//
//		if err == nil {
//			continue
//		}
//
//		resH, ok := Handlers(handlers).Handle(err, lang, handlers)
//		if ok {
//
//			results[fmt.Sprint(key)] = resH
//
//		} else {
//
//			res, ok := Handlers(handlers).Handle(err, lang, handlers)
//			if ok {
//				results[fmt.Sprint(key)] = res
//			} else {
//				results[fmt.Sprint(key)] = err.Error()
//			}
//		}
//
//	}
//
//	return results, true
//
//}
