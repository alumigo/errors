package errors

type Unwrappable interface {
	error
	Unwrap() error
}
