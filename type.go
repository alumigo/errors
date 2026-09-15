package errors

import (
	"fmt"
	"reflect"
)

type Type struct {
	Expected reflect.Type
	Given    reflect.Type
	Previous error
}

func NewType(
	expected reflect.Type,
	given reflect.Type,
	previous error,
) error {

	//if expected == reflect.TypeOf(reflect.Value{}) {
	//	panic("expected not to be a pointer to a struct")
	//}

	return &Type{
		Expected: expected,
		Given:    given,
		Previous: previous,
	}
}

func NewTypeFromValue(
	expected any,
	given any,
	previous error,
) error {
	return NewType(reflect.TypeOf(expected), reflect.TypeOf(given), previous)
}

func (receiver *Type) Error() string {

	return fmt.Sprintf("expected type %s, given %s", receiver.Expected, receiver.Given)
}

func (receiver *Type) UnWrap() error {

	return receiver.Previous
}
