package message

import (
	"github.com/alumigo/conversion"
	"github.com/alumigo/translator"
	"github.com/alumigo/validator/errors"
	"golang.org/x/text/language"
)

type Validator struct {
	translator map[string]conversion.Conversion[[]language.Tag, conversion.Conversion[*errors.Validator, any]]

	message translator.TranslatorAny
	translator.ComposeFromAny[*errors.Validator, any]
}

func NewValidator(
	translator map[string]conversion.Conversion[[]language.Tag, conversion.Conversion[*errors.Validator, any]],
	message translator.TranslatorAny,
) *Validator {

	result := &Validator{
		translator: translator,
		message:    message,
	}
	result.ComposeFromAny.Translator = result

	return result
}

func (this *Validator) Translate(value *errors.Validator, lang []language.Tag) (_ any, ok bool, err error) {

	var conf conversion.Conversion[[]language.Tag, conversion.Conversion[*errors.Validator, any]]
	conf, ok = this.translator[value.Validator().Name()]
	if !ok {
		return nil, false, nil
	}

	var trans conversion.Conversion[*errors.Validator, any]
	trans, ok, err = conf.Convert(lang)
	if !ok || err != nil {
		return nil, ok, err
	}

	var result any
	result, ok, err = trans.Convert(value)
	if !ok || err != nil {
		return nil, ok, err
	}

	prev := value.Unwrap()
	if prev != nil {

		var result2 any
		result2, ok, err = this.message.TranslateAny(prev, lang)
		if !ok || err != nil {
			return nil, ok, err
		}

		return []any{result, result2}, true, nil
	}

	return result, true, nil

}
