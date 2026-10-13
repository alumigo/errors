package errors

import (
	"fmt"
	"reflect"
)

type Conversion struct {
	Target reflect.Type
	Given  any
}

func NewConversion(
	given any,
	target reflect.Type,
) *Conversion {

	return &Conversion{
		Target: target,
		Given:  given,
	}
}

func NewConversionFromValue(
	given any,
	target any,
) *Conversion {

	return NewConversion(given, reflect.TypeOf(target))
}

func (receiver Conversion) Error() string {

	return fmt.Sprintf(
		"failed to convert %v value to %s.",
		receiver.Given,
		receiver.Target,
	)
}
