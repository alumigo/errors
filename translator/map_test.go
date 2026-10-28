package translator

import (
	"fmt"
	"testing"

	"github.com/alumigo/errors"
	"github.com/alumigo/function"
	"github.com/alumigo/translator"
	"github.com/stretchr/testify/assert"
	"golang.org/x/text/language"
)

func TestMap(t *testing.T) {

	tests := []struct {
		name           string
		argErrors      errors.Map
		argSubHandlers []translator.Translator[error, any]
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
			argSubHandlers: []translator.Translator[error, any]{
				NewWrapErrorParam[*errors.Type, any](function.ReturnOrPanic(NewTypeDefault())),
				NewError[error](),
			},
			argErrors: errors.Map{
				"name":    errors.NewTypeFromValue("", 1),
				"address": fmt.Errorf("error"),
			},
			expectResult: map[string]any{
				"name":    `expected type 'string', actual 'int'.`,
				"address": "*errors.errorString: error",
			},
			expectOk: true,
		},
	}

	for _, tc := range tests {

		t.Run(tc.name, func(t *testing.T) {

			instance := NewMap(translator.Translators[error, any](tc.argSubHandlers))
			result, ok, err := instance.Translate(tc.argErrors, []language.Tag{language.English})
			assert.Equal(t, tc.expectError, err)
			assert.Equal(t, tc.expectOk, ok)
			assert.Equal(t, tc.expectResult, result)
		})
	}
}
