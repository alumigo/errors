package errors

type Argument struct {
	Message string
}

func NewArgument(message string) *Argument {
	return &Argument{
		Message: message,
	}
}

func (arg *Argument) Error() string {
	return arg.Message
}
