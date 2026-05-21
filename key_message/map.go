package key_message

//
//import (
//	"slices"
//	"strings"
//
//	"github.com/samber/lo"
//)
//
//type Map map[string]Result
//
//func (this Map) WithPrefixKey(keys ...string) Result {
//
//	switch len(keys) {
//
//	case 0:
//		return this
//
//	case 1:
//		return Map{
//			keys[0]: this,
//		}
//
//	default:
//
//		mapped := Map{
//			keys[0]: this,
//		}
//
//		return mapped.WithPrefixKey(keys[1:]...)
//	}
//}
//
//func (this Map) Flatten() []Result {
//
//	preResults := make([]lo.Entry[string, Result], 0, len(this))
//
//	for key, value := range this {
//
//		if value == nil {
//			continue
//		}
//
//		preResults = append(preResults, lo.Entry[string, Result]{
//			Key:   key,
//			Value: value,
//		})
//
//	}
//
//	slices.SortStableFunc(preResults, func(a, b lo.Entry[string, Result]) int {
//		return strings.Compare(a.Key, b.Key)
//	})
//
//	results := lo.FlatMap(preResults, func(item lo.Entry[string, Result], _ int) []Result {
//		return Results(item.Value.Flatten()).WithPrefixKey(item.Key).Flatten()
//	})
//
//	return results
//}
//
//func (this Map) Keys() []string {
//
//	results := make([]string, 0, len(this))
//
//	for key, value := range this {
//
//		results = append(results, key)
//		results = append(results, value.Keys()...)
//	}
//
//	return results
//}
//
//func (this Map) Messages() []string {
//
//	results := make([]string, 0, len(this))
//
//	for _, value := range this {
//
//		results = append(results, value.Messages()...)
//	}
//
//	return results
//}
//
//func (this Map) Serialized() (any, error) {
//
//	return this.SerializedSlice()
//
//}
//
//func (this Map) SerializedSlice() ([]any, error) {
//
//	return Results(Results(this.Flatten()).Flatten()).SerializedSlice()
//
//}
//func (this Map) SerializedMap() (map[string]any, error) {
//
//	return Results(Results(this.Flatten()).Flatten()).SerializedMap()
//
//}
