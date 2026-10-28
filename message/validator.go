package message

import (
	"github.com/alumigo/conversion"
	"github.com/alumigo/translator"
	"github.com/alumigo/validator"
	"golang.org/x/text/language"
)

type Validator struct {
	translator conversion.Conversion[[]language.Tag, conversion.Conversion[validator.Error, any]]

	message translator.TranslatorAny
	name    string
	translator.ComposeFromAny[validator.Error, any]
}

func NewValidator(
	name string,
	translator conversion.Conversion[[]language.Tag, conversion.Conversion[validator.Error, any]],
	message translator.TranslatorAny,
) *Validator {

	result := &Validator{
		translator: translator,
		message:    message,
		name:       name,
	}
	result.ComposeFromAny.Translator = result

	return result
}

//func (this *Validator) Languages() []language.Tag {
//
//	return this.translator.Languages()
//}

func (this *Validator) Translate(value validator.Error, lang []language.Tag) (any, bool, error) {

	if value.Validator().Name() != this.name {
		return nil, false, nil
	}

	trans, ok, err := this.translator.Convert(lang)
	if !ok || err != nil {
		return nil, ok, err
	}

	result, ok, err2 := trans.Convert(value)
	if !ok || err2 != nil {
		return nil, ok, err2
	}

	prev := value.Unwrap()
	if prev != nil {

		result2, ok2, err3 := this.message.TranslateAny(prev, lang)

		if !ok2 || err3 != nil {
			return nil, ok2, err3
		}

		return []any{result, result2}, true, nil
	}

	return result, true, nil

}
