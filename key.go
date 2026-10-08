package errors

import (
	"fmt"
)

type Key struct {
	Given any
	PreviousError
}

func NewKey(
	given any,
	previous error,
) error {

	return &Value{
		Given:    given,
		Previous: previous,
	}
}

func (receiver *Key) Error() string {

	return fmt.Sprintf("key %v is invalid. %v", receiver.Given, receiver.Previous)
}
