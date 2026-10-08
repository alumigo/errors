package errors

import (
	"fmt"
	"reflect"
)

type Conversion struct {
	Target        reflect.Type
	Given         any
	PreviousError error
}

func NewConversion(
	given any,
	target reflect.Type,
	previousError error,
) *Conversion {

	return &Conversion{
		Target:        target,
		Given:         given,
		PreviousError: previousError,
	}
}

func NewConversionFromValue(
	given any,
	target any,
	previousError error,
) *Conversion {

	return NewConversion(given, reflect.TypeOf(target), previousError)
}

func (receiver Conversion) Error() string {

	return fmt.Sprintf(
		"unable to convert %v value to %s, %s.",
		receiver.Given,
		receiver.Target,
		receiver.PreviousError,
	)
}
