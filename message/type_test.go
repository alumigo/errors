package message

import (
	"testing"

	"github.com/alumigo/errors"
	"github.com/alumigo/i18n/conversion"
	"github.com/stretchr/testify/assert"
	"golang.org/x/text/language"
)

func TestType(t *testing.T) {

	tests := []struct {
		name         string
		argError     error
		argLang      language.Tag
		argHandlers  []Handler
		expectResult string
		expectOk     bool
		expectError  error
	}{
		{
			name:         "valid type, en",
			argError:     errors.NewTypeFromValue("", 1, nil),
			expectResult: "expected string, actual int.",
			argLang:      language.English,
			expectOk:     true,
		},
		{
			name:         "valid type, jap",
			argError:     errors.NewTypeFromValue("", 1, nil),
			expectResult: "期待値: string、実際値: int.",
			argLang:      language.Japanese,
			expectOk:     true,
		},
		{
			name:         "default type",
			argError:     errors.NewTypeFromValue("", 1, nil),
			expectResult: "expected string, actual int.",
			argLang:      language.Chinese,
			expectOk:     true,
		},
	}

	for _, tc := range tests {

		t.Run(tc.name, func(t *testing.T) {

			instances, err := conversion.NewTypeEn()
			assert.NoError(t, err)
			tmpl, err := NewType(instances.ConvertParamT)
			assert.NoError(t, err)

			result, ok, err2 := tmpl.Handle(tc.argError, tc.argLang, tc.argHandlers)
			assert.Equal(t, tc.expectResult, result)
			assert.Equal(t, tc.expectOk, ok)
			assert.Equal(t, tc.expectError, err2)

		})
	}
}
