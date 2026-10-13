package message

import (
	"golang.org/x/text/language"
)

type HandlerT[Error error] interface {
	ComposeHandlerT[Error]
	Handler
}

type Handler interface {
	Handle(err error, lang language.Tag, subHandlers []Handler) (any, bool, error)
}

type ComposeHandlerT[Error error] interface {
	HandleT(err Error, lang language.Tag, subHandlers []Handler) (any, bool, error)
}
