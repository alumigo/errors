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

	expected := ""
	if receiver.Expected != nil {
		expected = receiver.Expected.String()
	}

	given := ""
	if receiver.Given != nil {
		given = receiver.Given.String()
	}

	return fmt.Sprintf(`expected type '%s', got '%s'`, expected, given)
}
