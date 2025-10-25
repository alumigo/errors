package errorss

import (
	"fmt"
	"strings"
)

type ErrorsMap map[string]error

func (receiver ErrorsMap) Error() string {

	parts := make([]string, 0, len(receiver))
	for key, err := range receiver {
		parts = append(parts, fmt.Sprintf("%s: %s", key, err.Error()))
	}
	return strings.Join(parts, "\r\n")
}
