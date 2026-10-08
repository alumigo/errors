package errors

//
//import "fmt"
//
//type Argument struct {
//	PreviousError
//	Message string
//}
//
//func NewArgument(message string, prev error) *Argument {
//
//	return &Argument{
//		Previous: prev,
//		Message:  message,
//	}
//}
//
//func (this *Argument) Unwrap() error {
//
//	return this.Previous
//}
//
//func (this *Argument) Error() string {
//
//	return fmt.Sprintf("invalid argument '%s', %s", this.Message, this.Previous.Error())
//}
