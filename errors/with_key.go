package errors

import "fmt"

type WithKey struct {
	Key      []any
	Previous error
}

func NewWithKey(key []any, previous error) error {

	if withKey, ok := previous.(*WithKey); ok {

		return &WithKey{
			Key:      append(key, withKey.Key...),
			Previous: withKey.Previous,
		}
	}

	return &WithKey{
		Key:      key,
		Previous: previous,
	}
}

func NewWithKeySkipEmpty(key []any, previous error) error {

	if len(key) == 0 || previous == nil {
		return previous
	}

	return NewWithKey(key, previous)
}

func (receiver *WithKey) Error() string {

	return fmt.Sprintf(`invalid at key "%s" %s`, receiver.Key, receiver.Previous)
}

func (receiver *WithKey) Unwrap() error {

	return receiver.Previous
}
