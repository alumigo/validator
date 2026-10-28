package template

import (
	"testing"

	"github.com/alumigo/function"
	"github.com/alumigo/template"
	"github.com/alumigo/translator/container"
	conversion2 "github.com/alumigo/translator/conversion"
	"github.com/alumigo/validator"
	"github.com/stretchr/testify/assert"
	"golang.org/x/text/language"
)

func TestBoolean(t *testing.T) {

	tpl, err := NewBoolean(nil, template.CallbackFromConversion(function.ReturnOrPanic(conversion2.NewValueEn()).Convert))
	assert.NoError(t, err)

	mapped, err := template.SplitLanguage(tpl, false)
	assert.NoError(t, err)

	tm := container.NewMapLanguageWithDefaultLanguage[template.Template](mapped, language.English, nil)

	c := container.NewMapLanguageWrapConversion[validator.Error](tm)

	//mapped, err := container.NewMapLanguageFromTemplateKey[validator.Error](tpl, language.English, false, nil)
	//assert.NoError(t, err)

	for _, lang := range c.Languages() {

		converter, ok, err := c.Convert([]language.Tag{lang})
		assert.NoError(t, err, lang)
		assert.True(t, ok, lang)
		assert.NotEmpty(t, converter, lang)

		result, ok, err := converter.ConvertAny(
			validator.NewBoolean(true).Validate(false),
		)
		assert.NoError(t, err, lang)
		assert.True(t, ok, lang)
		assert.NotEmpty(t, result, lang)
	}

}
