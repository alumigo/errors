package message

import (
	"fmt"

	"github.com/alumigo/errors"
	"golang.org/x/text/language"
)

type Map struct {
	ComposeHandler[errors.Map]
	message Message
}

func NewMap(message Message) *Map {

	result := &Map{
		message: message,
	}

	result.ComposeHandler.MessageT = result

	return result
}

func (this *Map) MessageT(
	value errors.Map,
	lang language.Tag,
) (any, bool, error) {

	results := make(map[string]any, len(value))

	for key, err := range value {

		if err == nil {
			continue
		}

		subResult, ok, err2 := this.message.Message(err, lang /*, handlers*/)
		if !ok || err2 != nil {
			return nil, ok, err2
		}

		results[fmt.Sprint(key)] = subResult

	}

	if len(results) == 0 {
		return nil, true, nil
	}

	return results, true, nil

}
