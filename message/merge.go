package message

import (
	"slices"
)

func Merge(handlers1 []Handler, handlers2 []Handler) []Handler {

	if len(handlers1) == 0 {
		return handlers2
	}

	if len(handlers2) == 0 {
		return handlers1
	}

	return slices.Concat(handlers1, handlers2)
}
