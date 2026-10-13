package message

import (
	"golang.org/x/text/language"
)

type Messages []Message

func (this Messages) Message(value error, lang language.Tag /*, subHandlers []Message*/) (any, bool, error) {

	for _, h := range this {

		result, ok, err := h.Message(value, lang /*, handlers*/)
		if ok || err != nil {
			return result, ok, err
		}
	}

	return nil, false, nil
}
