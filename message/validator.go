package message

import (
	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	"github.com/alumigo/errors/message"
	"github.com/alumigo/validator"
	"github.com/alumigo/validator/template"
	"github.com/samber/lo"

	"golang.org/x/text/language"
)

type Validator struct {
	translator container.MapContainerT[language.Tag, conversion.Parameter[lo.Entry[string, *validator.ErrorValidator]]]
	message    message.Message
	message.ComposeHandler[*validator.ErrorValidator]
}

func NewValidator(
	translator container.MapContainerT[language.Tag, conversion.Parameter[lo.Entry[string, *validator.ErrorValidator]]],
	message message.Message,
) *Validator {

	result := &Validator{
		translator: translator,
		message:    message,
	}
	result.ComposeHandler.MessageT = result

	return result
}

func NewValidatorDefault(
	message message.Message,
	defaultLanguage language.Tag,
	// Type func(any) (string, error),
	// value func(any) (string, error),
) (*Validator, error) {

	all, err := template.AllLanguageMapped(defaultLanguage)
	if err != nil {
		return nil, err
	}

	return NewValidator(all, message), nil
}

func (this *Validator) MessageT(value *validator.ErrorValidator, lang language.Tag) (any, bool, error) {

	translator, ok, err := this.translator.GetItemT(lang)
	if !ok || err != nil {
		return nil, ok, err
	}

	result, err2 := translator.ConvertParam(lo.Entry[string, *validator.ErrorValidator]{
		Key:   value.Validator.Name(),
		Value: value,
	})

	if value.Previous != nil {
		result2, ok2, err3 := this.Message(value.Previous, lang)
		if !ok2 || err3 != nil {
			return nil, ok2, err3
		}

		return []any{result, result2}, true, nil
	}

	return result, err2 == nil, err2
	//
	//translated, e := translator.TranslateT(translatable2.ValidatorParam{
	//	Error: err,
	//	Translate: func(a error) (any, error) {
	//		res, ok := this.Handle(a, lang, h)
	//		// TODO HANDLE
	//		_ = ok
	//		return res, nil
	//	},
	//})
	//if e != nil {
	//	return message.HandlersExclude(this, h, e, lang)
	//}
	//return translated, true

}
