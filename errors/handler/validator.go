package handler

import (
	"github.com/aeralia/errors/handler"
	"github.com/aeralia/errors/key_message"
	"github.com/aeralia/i18n/language_mapped"
	"github.com/aeralia/i18n/translatable"
	errors2 "github.com/aeralia/validator/errors"
	"golang.org/x/text/language"
)

type Validator struct {
	translator *language_mapped.LanguageMapped[translatable.Translatable]
}

func NewValidator(translator *language_mapped.LanguageMapped[translatable.Translatable]) *Validator {

	return &Validator{
		translator: translator,
	}
}

func (this *Validator) Handle(err *errors2.Validator, lang language.Tag, handlers []handler.Handler) (any, error) {

	name := err.Validator.Name()
	translated, e := this.translator.Translate(lang).Translate(name, err)
	return key_message.NewResultAnyOrError(translated, e), nil

}
