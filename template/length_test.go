package template

import (
	"testing"

	"github.com/alumigo/function"
	"github.com/alumigo/translator/container"
	conversion2 "github.com/alumigo/translator/conversion"
	"github.com/alumigo/validator"
	"github.com/stretchr/testify/assert"
	"golang.org/x/text/language"
)

func TestLength(t *testing.T) {

	tpl, err := NewLength(nil, function.ReturnOrPanic(conversion2.NewValueEn()).ConvertParamT)
	assert.NoError(t, err)

	mapped, err := container.NewMapLanguageFromTemplateKey[validator.Error](tpl, language.English, false, nil)
	assert.NoError(t, err)

	for lang, v := range mapped.IterateT {

		result, ok, err := v.Convert(
			validator.NewSliceLength[[]string](
				validator.NewMinimum(0, false),
			).ValidateT([]string{}),
		)
		assert.NoError(t, err, lang)
		assert.True(t, ok, lang)
		assert.NotEmpty(t, result, lang)
	}

}
