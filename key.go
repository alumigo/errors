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

	return &Key{
		Given:    given,
		Previous: previous,
	}
}

func (receiver *Key) Error() string {

	return fmt.Sprintf("key '%v' is invalid. %s", receiver.Given, receiver.PreviousError.Error())
}
