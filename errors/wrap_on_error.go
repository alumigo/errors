package errors

func WrapOnError(err error, fn func(error) error) error {

	if err != nil {
		return fn(err)
	}

	return nil
}
