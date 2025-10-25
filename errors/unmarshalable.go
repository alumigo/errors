package errors

import (
	"github.com/aeralia/i18n/translatable"
)

type Unmarshalable[Type any] interface {
	Unmarshalable() any
}

type Translatable interface {
	Translate(translatable2 translatable.Translatable) any
}
