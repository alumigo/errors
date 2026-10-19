package translator

import (
	"testing"

	"github.com/alumigo/translator"

	"github.com/alumigo/errors"
	"github.com/alumigo/function"
	"github.com/stretchr/testify/assert"
	"golang.org/x/text/language"
)

func TestKey(t *testing.T) {

	tests := []struct {
		name         string
		argError     error
		argLang      language.Tag
		argHandlers  translator.TranslatorFrom[error]
		expectResult any
		expectOk     bool
		expectError  error
	}{
		{
			name:     "valid type, en",
			argError: errors.NewKey("1", errors.NewTypeFromValue(0, "")),
			expectResult: []any{
				"key '1' is invalid.",
				"expected type 'int', actual 'string'.",
			},
			argLang:  language.English,
			expectOk: true,
			argHandlers: translator.TranslatorsFrom[error]{
				func() translator.TranslatorFrom[error] {
					tmpl := function.ReturnOrPanic(NewTypeDefault())
					return tmpl
				}(),
			},
		},
	}

	for _, tc := range tests {

		t.Run(tc.name, func(t *testing.T) {

			tmpl, err := NewKeyDefault(
				tc.argHandlers,
			)
			assert.NoError(t, err)

			result, ok, err2 := tmpl.Translate(tc.argError, tc.argLang)
			assert.Equal(t, tc.expectResult, result)
			assert.Equal(t, tc.expectOk, ok)
			assert.Equal(t, tc.expectError, err2)

		})
	}
}
