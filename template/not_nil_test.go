package template

//
//import (
//	"testing"
//
//	"github.com/alumigo/translator/container"
//	"github.com/alumigo/validator"
//	"github.com/stretchr/testify/assert"
//	"golang.org/x/text/language"
//)
//
//func TestNotNil(t *testing.T) {
//
//	tpl, err := NewNotNil(nil)
//	assert.NoError(t, err)
//
//	mapped, err := container.NewMapLanguageFromTemplateKey[validator.Error](tpl, language.English, false, nil)
//	assert.NoError(t, err)
//
//	for lang, v := range mapped.Iterate {
//
//		result, ok, err := v.ConvertAny(
//			validator.NewNotNil[string]().Validate(nil),
//		)
//		assert.NoError(t, err, lang)
//		assert.True(t, ok, lang)
//		assert.NotEmpty(t, result, lang)
//	}
//
//}
