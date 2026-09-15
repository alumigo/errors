package errors

import "errors"

func Is[Type error](err error) (ok bool) {

	var result Type

	result, ok = err.(Type)
	if ok {
		return
	}

	ok = errors.As(err, &result)
	return
}
