package errors

import "fmt"

type Message struct {
	PreviousError
	Message string
}

func NewMessage(
	message string,
	previous error,
) error {

	return &Message{
		Message:  message,
		Previous: previous,
	}
}

func (receiver *Message) Error() string {

	return fmt.Sprintf("%s, %s", receiver.Message, receiver.PreviousError.Error())
}

func (receiver *Message) UnWrap() error {

	return receiver.Previous
}
