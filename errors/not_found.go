package errors

import "fmt"

type NotFound struct {
	Key any
}

func NewNotFound(key any) *NotFound {
	return &NotFound{
		Key: key,
	}
}

func (this *NotFound) Error() string {

	return fmt.Sprintf("'%v' is not found", this.Key)
}
