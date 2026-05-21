package key_message

//
//import (
//	"fmt"
//)
//
//type Single struct {
//	Field struct {
//		Keys     []string
//		Messages []string
//	}
//}
//
//func NewResult(keys []string, messages []string) *Single {
//	result := &Single{}
//	result.Field.Keys = append([]string{}, keys...)
//	result.Field.Messages = messages
//	return result
//}
//
//func NewResultAny(data any) Result {
//
//	switch v := data.(type) {
//
//	case Result:
//		return v
//
//	case []Result:
//		return Results(v)
//
//	case []string:
//		return NewResult(nil, v)
//
//	case string:
//		return NewResult(nil, []string{v})
//
//	default:
//		return NewResultAny(fmt.Sprint(v))
//	}
//}
//
//func (this *Single) WithPrefixKey(keys ...string) Result {
//
//	clone := *this
//	clone.Field.Keys = append(keys, this.Field.Keys...)
//	return &clone
//}
//
//func NewResultAnyOrError(data any, err error) Result {
//
//	if err == nil {
//		return NewResultAny(data)
//	}
//
//	return NewResultAny(err)
//}
//
//func (this *Single) Keys() []string {
//	return this.Field.Keys
//
//}
//
//func (this *Single) Messages() []string {
//	return this.Field.Messages
//}
//
//func (this *Single) Flatten() []Result {
//
//	return []Result{this}
//}
//
//func (this *Single) Serialized() (any, error) {
//
//	return this.SerializedSlice()
//
//}
//
//func (this *Single) SerializedSlice() ([]any, error) {
//
//	return Results(Results(this.Flatten()).Flatten()).SerializedSlice()
//}
//
//func (this *Single) SerializedMap() (map[string]any, error) {
//
//	return Results(Results(this.Flatten()).Flatten()).SerializedMap()
//}
