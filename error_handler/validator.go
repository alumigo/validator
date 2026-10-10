package error_handler

import (
	"github.com/alumigo/errors/handler"
	"github.com/alumigo/i18n/translatable"
	"github.com/alumigo/validator"

	translatable2 "github.com/alumigo/validator/i18n/translatable"
	"golang.org/x/text/language"
)

type Validator struct {
	translator *translatable.Map[translatable.TranslatableT[translatable2.ValidatorParam]]
	handler.ComposeHandler[*validator.ErrorValidator]
}

func NewValidator(translator *translatable.Map[translatable.TranslatableT[translatable2.ValidatorParam]]) *Validator {

	result := &Validator{
		translator: translator,
	}
	result.ComposeHandler = handler.ComposeHandler[*validator.ErrorValidator]{
		HandlerT: result,
	}

	return result
}

func (this *Validator) HandleT(err *validator.ErrorValidator, lang language.Tag, h []handler.Handler) (any, bool) {

	// TODO FIX
	translator, ok, e := this.translator.GetItemT(lang)
	_ = e
	_ = ok
	translated, e := translator.TranslateT(translatable2.ValidatorParam{
		Error: err,
		Translate: func(a error) (any, error) {
			res, ok := this.Handle(a, lang, h)
			// TODO HANDLE
			_ = ok
			return res, nil
		},
	})
	if e != nil {
		return handler.HandlersExclude(this, h, e, lang)
	}
	return translated, true

}
