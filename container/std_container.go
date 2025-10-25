package container

type StdErrorContainer[Err error] struct {
	Value Err
}

func NewErrorContainer[Err error](
	Error Err,
) *StdErrorContainer[Err] {
	return &StdErrorContainer[Err]{
		Value: Error,
	}
}

func (receiver *StdErrorContainer[Err]) SetError(res Err) {
	receiver.Value = res
}

func (receiver *StdErrorContainer[Err]) Error() Err {
	return receiver.Value
}
