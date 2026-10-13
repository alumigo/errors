package message

import (
	"github.com/alumigo/errors"

	"golang.org/x/text/language"
)

type Unwrapper[E errors.Unwrappable] struct {
	ComposeHandler[E]
	message Message
}

func NewUnwrapper[E errors.Unwrappable](
	message Message,
) *Unwrapper[E] {

	result := &Unwrapper[E]{
		message: message,
	}
	result.ComposeHandler.MessageT = result
	return result
}

func (this *Unwrapper[E]) MessageT(value E, lang language.Tag /*, subHandlers []Handler*/) (any, bool, error) {

	result, ok, err2 := this.message.Message(value.Unwrap(), lang)
	if ok || err2 != nil {
		return result, ok, err2
	}

	return nil, false, nil

}
