package handler

import (
	"github.com/aeralia/errors/handler"
	handlers2 "github.com/aeralia/errors/handlers"
	"github.com/aeralia/errors/key_message"
	"github.com/aeralia/i18n/language_mapped"
	"github.com/aeralia/i18n/translatable"
	errors2 "github.com/aeralia/validator/errors"
	"golang.org/x/text/language"
)

type ValidatorMap struct {
	validator *Validator
}

func NewValidatorMap(translator *language_mapped.LanguageMapped[translatable.Translatable]) *ValidatorMap {

	return &ValidatorMap{
		validator: NewValidator(translator),
	}
}

func (this *ValidatorMap) Handle(err errors2.Map, lang language.Tag, handlers []handler.Handler) (any, error) {

	results := make(key_message.Map, len(handlers))
	for key, result := range err {

		resH, e := handlers2.Handlers(handlers).Handle(result, lang, handlers)
		res := key_message.NewResultAnyOrError(resH, e)

		results[key] = res
	}

	return results, nil

}
