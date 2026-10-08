package errors

//
//import "fmt"
//
//type WithKey struct {
//	Key      any
//	Previous error
//}
//
//func NewWithKey(key any, previous error) error {
//
//	//if withKey, ok := previous.(*WithKey); ok {
//	//
//	//	return &WithKey{
//	//		Key:      key,
//	//		Previous: withKey.Previous,
//	//	}
//	//}
//
//	return &WithKey{
//		Key:      key,
//		Previous: previous,
//	}
//}
//
//func NewWithKeySkipEmpty(key any, previous error) error {
//
//	if key == nil || previous == nil {
//		return previous
//	}
//
//	return NewWithKey(key, previous)
//}
//
//func (receiver *WithKey) Error() string {
//
//	return fmt.Sprintf(`invalid at key "%v" %s`, receiver.Key, receiver.Previous)
//}
//
//func (receiver *WithKey) Unwrap() error {
//
//	return receiver.Previous
//}
