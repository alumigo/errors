package errors

import (
	"fmt"
)

type Value struct {
	Given any
	PreviousError
}

func NewValue(
	given any,
	previous error,
) error {

	return &Value{
		Given:    given,
		Previous: previous,
	}
}

func (receiver *Value) Error() string {

	return fmt.Sprintf("value '%v' is invalid. %s", receiver.Given, receiver.PreviousError.Error())
}
