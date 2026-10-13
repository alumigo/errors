package errors

import (
	"fmt"
	"reflect"
)

type Type struct {
	Expected reflect.Type
	Given    reflect.Type
}

func NewType(
	expected reflect.Type,
	given reflect.Type,
) error {

	//if expected == reflect.TypeOf(reflect.Value{}) {
	//	panic("expected not to be a pointer to a struct")
	//}

	return &Type{
		Expected: expected,
		Given:    given,
	}
}

func NewTypeFromValue(
	expected any,
	given any,
) error {
	return NewType(reflect.TypeOf(expected), reflect.TypeOf(given))
}

func (receiver *Type) Error() string {

	return fmt.Sprintf(`expected type "%s", got "%s"`, receiver.Expected, receiver.Given)
}
