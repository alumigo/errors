package errors

type PreviousError struct {
	Previous error
}

func (this PreviousError) Unwrap() error {

	return this.Previous
}

func (this PreviousError) Error() string {

	if this.Previous != nil {

		return this.Previous.Error()
	}

	return ""
}
