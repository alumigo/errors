package errors

import "fmt"

type NotFound struct {
}

func NewNotFound() *NotFound {
	return &NotFound{}
}

func (this *NotFound) Error() string {

	return fmt.Sprintf("is not found")
}
