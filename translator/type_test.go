package translator

import (
	"testing"

	"github.com/alumigo/errors"
	"github.com/alumigo/function"
	"github.com/alumigo/translator"
	"github.com/stretchr/testify/assert"
	"golang.org/x/text/language"
)

func TestTypeCompatibility(t *testing.T) {

	var _ translator.Translator = function.ReturnOrPanic(NewTypeDefault())
	var _ translator.TranslatorFrom[error] = function.ReturnOrPanic(NewTypeDefault())
	var _ translator.TranslatorFromTo[*errors.Type, any] = function.ReturnOrPanic(NewTypeDefault())
}

func TestType(t *testing.T) {

	tests := []struct {
		name         string
		argError     error
		argLang      language.Tag
		argHandlers  []translator.TranslatorFrom[error]
		expectResult string
		expectOk     bool
		expectError  error
	}{
		{
			name:         "valid type, en",
			argError:     errors.NewTypeFromValue("", 1),
			expectResult: "expected type 'string', actual 'int'.",
			argLang:      language.English,
			expectOk:     true,
		},
		{
			name:         "valid type, jap",
			argError:     errors.NewTypeFromValue("", 1),
			expectResult: "期待値 'string'、実際値 'int'.",
			argLang:      language.Japanese,
			expectOk:     true,
		},
		{
			name:         "default type",
			argError:     errors.NewTypeFromValue("", 1),
			expectResult: "expected type 'string', actual 'int'.",
			argLang:      language.Chinese,
			expectOk:     true,
		},
	}

	for _, tc := range tests {

		t.Run(tc.name, func(t *testing.T) {

			tmpl, err := NewTypeDefault()
			assert.NoError(t, err)

			result, ok, err2 := tmpl.Translate(tc.argError, tc.argLang /*, tc.argHandlers*/)
			assert.Equal(t, tc.expectResult, result)
			assert.Equal(t, tc.expectOk, ok)
			assert.Equal(t, tc.expectError, err2)

		})
	}
}
