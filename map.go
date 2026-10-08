package errors

import (
	"fmt"
	"strings"
)

type Map map[any]error

func NewMap(errors map[any]error) error {

	for _, err := range errors {

		if err != nil {

			return Map(errors)
		}
	}

	return nil

}

func NewMapSkipEmpty(errors map[any]error) error {

	if len(errors) == 0 {
		return nil
	}

	return NewMap(errors)

}

func (receiver Map) NilIfEmpty() error {

	if len(receiver) == 0 {
		return nil
	}

	return receiver
}

func (receiver Map) Error() string {

	parts := make([]string, 0, len(receiver))
	for key, err := range receiver {
		parts = append(parts, fmt.Sprintf("%s: %s", key, err.Error()))
	}
	return strings.Join(parts, "\r\n")
}
