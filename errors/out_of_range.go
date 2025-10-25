package errors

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

	return "TODO "
}
