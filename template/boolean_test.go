package template

import (
	"testing"

	"github.com/alumigo/errors/message"
	"github.com/alumigo/function"
	container2 "github.com/alumigo/i18n/container"
	conversion2 "github.com/alumigo/i18n/conversion"
	"github.com/alumigo/validator"
	"github.com/stretchr/testify/assert"
	"golang.org/x/text/language"
)

func TestValidateBoolean(t *testing.T) {

	tests := []struct {
		name        string
		argLanguage language.Tag
		argError    error
		argResult   any
	}{
		{
			name:        "boolean",
			argLanguage: language.English,
			argError:    validator.NewBoolean(true).Validate(false),
			argResult:   "must a boolean true",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {

			tmpl := function.ReturnOrPanic(NewBoolean(
				nil,
				function.ReturnOrPanic(conversion2.NewValueEn()).ConvertParamT,
			))

			mapped, err := container2.NewMapLanguageFromTemplateKey[*validator.ErrorValidator[*validator.Boolean]](tmpl, language.English, false, nil)
			assert.NoError(t, err)

			m := message.NewLanguage[*validator.ErrorValidator[*validator.Boolean]](mapped)
			result, ok, err := m.Message(tc.argError, tc.argLanguage)
			assert.NoError(t, err)
			assert.True(t, ok)
			assert.Equal(t, tc.argResult, result)
		})
	}
}
