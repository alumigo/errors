package errors

type Unwrapper interface {
	error
	Unwrap() error
}
