package message

import (
	"testing"

	"github.com/alumigo/errors"
	"github.com/alumigo/function"
	"github.com/alumigo/i18n/conversion"
	"github.com/stretchr/testify/assert"
	"golang.org/x/text/language"
)

func TestKey(t *testing.T) {

	tests := []struct {
		name         string
		argError     error
		argLang      language.Tag
		argHandlers  Message
		expectResult any
		expectOk     bool
		expectError  error
	}{
		{
			name:     "valid type, en",
			argError: errors.NewKey("1", errors.NewTypeFromValue(0, "")),
			expectResult: []any{
				`key "1" is invalid.`,
				`expected type "int", got "string".`,
			},
			argLang:  language.English,
			expectOk: true,
			argHandlers: Messages{
				func() Message {
					instances := function.ReturnOrPanic(conversion.NewTypeEn())
					tmpl := function.ReturnOrPanic(NewType(instances.ConvertParamT))
					return tmpl
				}(),
			},
		},
		//{
		//	name:         "valid type, jap",
		//	argError:     errors.NewTypeFromValue("", 1),
		//	expectResult: "期待値: string、実際値: int.",
		//	argLang:      language.Japanese,
		//	expectOk:     true,
		//},
		//{
		//	name:         "default type",
		//	argError:     errors.NewTypeFromValue("", 1),
		//	expectResult: "expected type string, got int.",
		//	argLang:      language.Chinese,
		//	expectOk:     true,
		//},
	}

	for _, tc := range tests {

		t.Run(tc.name, func(t *testing.T) {

			tmpl, err := NewKey(
				function.ReturnOrPanic(conversion.NewValueEn()).ConvertParamT,
				tc.argHandlers,
				//func(v any) (string, error) {
				//	return Messages(tc.argHandlers).Message(v)
				//},
			)
			assert.NoError(t, err)

			result, ok, err2 := tmpl.Message(tc.argError, tc.argLang /*, tc.argHandlers*/)
			assert.Equal(t, tc.expectResult, result)
			assert.Equal(t, tc.expectOk, ok)
			assert.Equal(t, tc.expectError, err2)

		})
	}
}
