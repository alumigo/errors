package errorss

import (
	"strings"

	"github.com/samber/lo"
)

type Errors []error

func NewErrors(errors []error) error {

	//errors = lo.Filter(errors, func(item error, _ int) bool {
	//	return item != nil
	//})

	if len(errors) == 0 {
		return nil
	}

	return Errors(errors)
}

func (receiver Errors) Error() string {

	messages := lo.Map(receiver, func(item error, index int) string {
		return item.Error()
	})

	return strings.Join(messages, ", ")
}
