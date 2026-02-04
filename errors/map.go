package errors

import (
	"fmt"
	"strings"
)

type Map map[any]error

func NewMap(errors map[any]error) error {

	if len(errors) == 0 {
		return nil
	}

	for _, err := range errors {

		if err != nil {

			return Map(errors)
		}
	}

	return nil

}

func (receiver Map) Error() string {

	parts := make([]string, 0, len(receiver))
	for key, err := range receiver {
		parts = append(parts, fmt.Sprintf("%s: %s", key, err.Error()))
	}
	return strings.Join(parts, "\r\n")
}
