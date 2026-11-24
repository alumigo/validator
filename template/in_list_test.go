package template

import (
	"testing"

	"github.com/alumigo/template"
	"github.com/alumigo/translator/container"
	"github.com/alumigo/validator"
	"github.com/alumigo/validator/errors"
	"github.com/stretchr/testify/assert"
	"golang.org/x/text/language"
)

func TestInList(t *testing.T) {

	tpl, err := NewInList(nil)
	assert.NoError(t, err)

	mapped, err := template.SplitLanguage(tpl, false)
	assert.NoError(t, err)

	tm := container.NewMapLanguageWithDefaultLanguage[template.Template](mapped, language.English, nil)

	c := container.NewMapLanguageWrapConversion[*errors.Validator](tm)

	for _, lang := range c.Languages() {

		converter, ok, err := c.Convert([]language.Tag{lang})
		assert.NoError(t, err, lang)
		assert.True(t, ok, lang)
		assert.NotEmpty(t, converter, lang)

		result, ok, err := converter.ConvertAny(
			validator.NewInList([]string{"A", "B"}).Validate("C"),
		)
		assert.NoError(t, err, lang)
		assert.True(t, ok, lang)
		assert.NotEmpty(t, result, lang)
	}

}
