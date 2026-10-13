package message

//
//import (
//	"github.com/alumigo/errors"
//	"github.com/samber/lo"
//	"golang.org/x/text/language"
//)
//
//type Errors struct {
//	ComposeHandler[errors.Errors]
//}
//
//func NewErrors() *Errors {
//
//	result := &Errors{}
//	result.ComposeHandler = ComposeHandler[errors.Errors]{
//		HandlerT: result,
//	}
//
//	return result
//}
//
//func (this *Errors) HandleT(errors errors.Errors, lang language.Tag, handlers []Handler) (any, bool) {
//
//	errors = lo.Filter(errors, func(item error, index int) bool {
//		return item != nil
//	})
//
//	length := len(errors)
//	if length == 0 {
//
//		return nil, false
//	}
//
//	results := make([]any, length)
//
//	for i, err := range errors {
//
//		if err == nil {
//			continue
//		}
//
//		res, ok := Handlers(handlers).Handle(err, lang, handlers)
//		if ok {
//			results[i] = res
//		} else {
//			results[i] = err.Error()
//		}
//
//	}
//
//	return results, true
//
//}
//
////func (this *Validator) HandleT(err errors2.Error, lang language.Tag, handlers []handler.HandlerT) (any, bool) {
////
////	translated := this.translator.Translate(err.Validator.Named(), err)
////
////	result := result2.Single{
////		Keys:     err.Keys,
////		Messages: []string{translated},
////	}
////
////	if err.Previous == nil {
////		return result, true
////	}
////
////	prevResults, ok := handlers2.Handlers(handlers).HandleT(err.Previous, lang, handlers)
////	if ok {
////		switch asserted := prevResults.(type) {
////
////		case result2.Single:
////			return this.Merge(result, []result2.Single{asserted}), true
////
////		case []result2.Single:
////			return this.Merge(result, asserted), true
////
////		case []string:
////			result.Messages = append(result.Messages, asserted...)
////			return []result2.Single{result}, true
////
////		case string:
////			result.Messages = append(result.Messages, asserted)
////			return []result2.Single{result}, true
////
////		default:
////			result.Messages = append(result.Messages, fmt.Sprint(asserted))
////			return []result2.Single{result}, true
////		}
////
////	}
////
////	result.Messages = append(result.Messages, err.Previous.Error())
////	return []result2.Single{result}, true
////
////}
//
////func (this *Validator) Merge(result result2.Single, subs []result2.Single) []result2.Single {
////
////	results := []result2.Single{
////		result,
////	}
////
////	for _, sub := range subs {
////		sub.Keys = append(arrutil.CloneSlice(result.Keys), sub.Keys...)
////		results = append(results, sub)
////	}
////
////	return results
////}
