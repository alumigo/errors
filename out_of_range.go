package errors

import "fmt"

type OutOfRange struct {
	Max   int
	Given int
}

func NewOutOfRange(max int, given int) *OutOfRange {
	return &OutOfRange{
		Given: given,
		Max:   max,
	}
}

func (receiver *OutOfRange) Error() string {

	return fmt.Sprintf("%d is out of range, max is %d", receiver.Given, receiver.Max)
}
