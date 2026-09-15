package errors

import "errors"

func As[Type error](err error) (result Type, ok bool) {

	result, ok = err.(Type)
	if ok {
		return
	}

	ok = errors.As(err, &result)
	return
}
