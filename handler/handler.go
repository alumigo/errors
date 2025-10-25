package handler

import (
	"golang.org/x/text/language"
)

type Handler interface {
	Handle(err error, lang language.Tag, subHandlers []Handler) (any, error)
}

type HandlerT[Error error] interface {
	Handle(err Error, lang language.Tag, subHandlers []Handler) (any, error)
}
