package handler

import (
	"slices"
)

func MergeHandlers(handlers1 []Handler, handlers2 []Handler) []Handler {

	if len(handlers1) == 0 {
		return handlers2
	}

	if len(handlers2) == 0 {
		return handlers1
	}

	return slices.Concat(handlers1, handlers2)
}
