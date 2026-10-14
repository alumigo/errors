package message

import (
	"fmt"
	"testing"

	"github.com/alumigo/errors"
	"github.com/alumigo/function"
	"github.com/alumigo/i18n/conversion"
	"github.com/stretchr/testify/assert"
	"golang.org/x/text/language"
)

func TestErrors(t *testing.T) {
	tests := []struct {
		name           string
		argErrors      errors.Errors
		argSubHandlers []Message
		expectResult   any
		expectOk       bool
		expectError    error
	}{
		{
			name:         "empty list",
			argErrors:    nil,
			expectResult: nil,
			expectOk:     true,
		},
		{
			name: "ignores nil entries and falls back to error strings",
			argSubHandlers: []Message{
				function.ReturnOrPanic(NewTypeDefault(function.ReturnOrPanic(conversion.NewTypeEn()).ConvertParamT)),
				NewError[error](),
			},
			argErrors: errors.Errors{
				nil,
				errors.NewTypeFromValue("", 1),
				fmt.Errorf("error"),
			},
			expectResult: []any{
				"expected type 'string', got 'int'.",
				"error",
			},
			expectOk: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {

			result, ok, err := NewErrors(Messages(tc.argSubHandlers)).MessageT(tc.argErrors, language.English /*, tc.argSubHandlers*/)
			assert.Equal(t, tc.expectError, err)
			assert.Equal(t, tc.expectOk, ok)
			assert.Equal(t, tc.expectResult, result)
		})
	}
}
