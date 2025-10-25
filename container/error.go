package container

// ErrorGetter is a generic interface combining ErrorSetter and Accessor for managing Messages of type Res.
type ErrorContainer[Err error] interface {
	ErrorSetter[Err]
	ErrorGetter[Err]
}

// ErrorSetter is a generic interface for mutating and setting a Error of a specified type Res.
type ErrorSetter[Err error] interface {
	SetError(Err)
}

// Accessor is a generic interface for accessing a Error of a specified type Res.
type ErrorGetter[Err error] interface {
	Error() Err
}
