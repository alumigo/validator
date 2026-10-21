package message

import (
	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	"github.com/alumigo/errors/translator"
	"github.com/alumigo/validator"
	"golang.org/x/text/language"
)

type Validator struct {
	translator container.MapContainerT[language.Tag, conversion.SourceAny[validator.Error]]
	message    translator.Translator
	name       string
	translator.ComposeTranslator[validator.Error]
}

func NewValidator(
	name string,
	translator container.MapContainerT[language.Tag, conversion.SourceAny[validator.Error]],
	message translator.Translator,
) *Validator {

	result := &Validator{
		translator: translator,
		message:    message,
		name:       name,
	}
	result.ComposeTranslator.TranslatorT = result

	return result
}

func (this *Validator) TranslateT(value validator.Error, lang language.Tag) (any, bool, error) {

	if value.Validator().Name() != this.name {
		return nil, false, nil
	}

	translator, ok, err := this.translator.GetItemT(lang)
	if !ok || err != nil {
		return nil, ok, err
	}

	result, err2 := translator.ConvertFrom(value)
	if err2 != nil {
		return nil, false, err2
	}

	prev := value.Unwrap()
	if prev != nil {

		result2, ok2, err3 := this.message.TranslateP(prev, lang)

		if !ok2 || err3 != nil {
			return nil, ok2, err3
		}

		return []any{result, result2}, true, nil
	}

	return result, true, nil

}
