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

func TestMap(t *testing.T) {

	tests := []struct {
		name           string
		argErrors      errors.Map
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
			argErrors: errors.Map{
				"name":    errors.NewTypeFromValue("", 1),
				"address": fmt.Errorf("error"),
			},
			expectResult: map[string]any{
				"name":    `expected type 'string', got 'int'.`,
				"address": "error",
			},
			expectOk: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {

			instance := NewMap(Messages(tc.argSubHandlers))
			result, ok, err := instance.MessageT(tc.argErrors, language.English)
			assert.Equal(t, tc.expectError, err)
			assert.Equal(t, tc.expectOk, ok)
			assert.Equal(t, tc.expectResult, result)
		})
	}
}
