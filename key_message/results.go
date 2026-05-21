package key_message

//
//import (
//	"slices"
//	"strings"
//
//	"github.com/gookit/goutil/arrutil"
//	"github.com/samber/lo"
//)
//
//type Results []Result
//
//func (this Results) WithPrefixKey(keys ...string) Result {
//
//	return Results(lo.Map(this, func(item Result, _ int) Result {
//
//		return item.WithPrefixKey(keys...)
//	}))
//
//}
//
//func (this Results) Serialized() (any, error) {
//
//	return this.SerializedSlice()
//}
//
//func (this Results) SerializedSlice() ([]any, error) {
//
//	results := make([]any, 0, len(this))
//
//	for _, result := range this.Flatten() {
//
//		results = append(results, map[string]any{
//			"key":     strings.Join(result.Keys(), "."),
//			"message": result.Messages(),
//		})
//	}
//
//	return results, nil
//}
//
//func (this Results) SerializedMap() (map[string]any, error) {
//
//	results := make(map[string]any, len(this))
//
//	for _, result := range this.Flatten() {
//
//		results[strings.Join(result.Keys(), ".")] = result.Messages()
//
//	}
//
//	return results, nil
//}
//
//func (this Results) Keys() []string {
//
//	return lo.FlatMap(this, func(item Result, index int) []string {
//		return item.Keys()
//	})
//}
//
//func (this Results) Messages() []string {
//
//	return lo.FlatMap(this, func(item Result, index int) []string {
//		return item.Messages()
//	})
//}
//
//func (this Results) Flatten() []Result {
//
//	result := lo.FlatMap(this, func(item Result, index int) []Result {
//		return item.Flatten()
//	})
//
//	results := lo.Map(result, func(item Result, _ int) *Single {
//		return item.(*Single)
//	})
//
//	return this.Merge(results)
//}
//
//func (this Results) Merge(results []*Single) []Result {
//
//	for i1 := range results {
//		if results[i1] == nil {
//			continue
//		}
//		for i2 := range results {
//			if i1 == i2 {
//				continue
//			}
//			if results[i2] == nil {
//				continue
//			}
//			if slices.Equal(results[i1].Field.Keys, results[i2].Field.Keys) {
//				results[i1].Field.Messages = append(results[i1].Field.Messages, results[i2].Field.Messages...)
//				results[i2] = nil
//			}
//		}
//	}
//
//	return arrutil.Map(results, func(input *Single) (target Result, find bool) {
//		return Result(input), input != nil
//	})
//}
