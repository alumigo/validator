package handler

import (
	"github.com/aeralia/errors/handler"
	"github.com/aeralia/i18n/language_mapped"
	"github.com/aeralia/i18n/translatable"
	errors2 "github.com/aeralia/validator/errors"
	"golang.org/x/text/language"
)

type Validator struct {
	translator *language_mapped.LanguageMapped[translatable.Translatable]
	handler.ComposeHandler[*errors2.Validator]
}

func NewValidator(translator *language_mapped.LanguageMapped[translatable.Translatable]) *Validator {

	result := &Validator{
		translator: translator,
	}
	result.ComposeHandler = handler.ComposeHandler[*errors2.Validator]{
		HandlerT: result,
	}
	return result
}

func (this *Validator) HandleT(err *errors2.Validator, lang language.Tag, h []handler.Handler) (any, bool) {

	name := err.Validator.Name()
	translated, e := this.translator.Translate(lang).Translate(name, err)
	if e != nil {
		return handler.HandlersExclude(this, h, e, lang)
		//return handlers.Handlers(h).Handle(e, lang, h)
	}
	return translated, true

}
