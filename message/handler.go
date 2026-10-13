package message

import (
	"golang.org/x/text/language"
)

type MessageT[Error error] interface {
	ComposeMessageT[Error]
	Message
}

type Message interface {
	Message(err error, lang language.Tag /*, subHandlers []Message*/) (any, bool, error)
}

type ComposeMessageT[Error error] interface {
	MessageT(err Error, lang language.Tag /*, subHandlers []Message*/) (any, bool, error)
}
