package handler

import (
	"github.com/aeralia/errors/handler"
	handlers2 "github.com/aeralia/errors/handlers"
	"github.com/aeralia/errors/key_message"
	"github.com/aeralia/i18n/language_mapped"
	"github.com/aeralia/i18n/translatable"
	errors2 "github.com/aeralia/validator/errors"
	"github.com/samber/lo"
	"golang.org/x/text/language"
)

type Validators struct {
	validator *Validator
}

func NewValidators(translator *language_mapped.LanguageMapped[translatable.Translatable]) *Validators {

	return &Validators{
		validator: NewValidator(translator),
	}
}

func (this *Validators) Handle(receiver errors2.Validators, lang language.Tag, handlers []handler.Handler) (any, error) {

	errs := lo.Filter(receiver, func(item error, index int) bool {
		return item != nil
	})

	//wrapped := lo.Map(errs, func(item error, index int) *errors2.Validator {
	//
	//	if validatorError, ok := item.(*errors2.Validator); ok {
	//		return validatorError
	//	}
	//
	//	return errors2.NewValidator(errors2.OptPrevious(item)).(*errors2.Validator)
	//})

	results := lo.Map(errs, func(item error, index int) key_message.Result {

		res, err := handlers2.Handlers(handlers).Handle(item, lang, handlers)
		result := key_message.NewResultAnyOrError(
			res, err,
		)

		//results := this.validator.HandleError(item, lang, handlers)
		return result
	})

	//return receiver.MergeResult(results)
	return key_message.Results(results), nil

}

//func (this *Validator) Handle(err errors2.Error, lang language.Tag, handlers []handler.Handler) (any, bool) {
//
//	translated := this.translator.Translate(err.Validator.Named(), err)
//
//	result := result2.Single{
//		Keys:     err.Keys,
//		Messages: []string{translated},
//	}
//
//	if err.Previous == nil {
//		return result, true
//	}
//
//	prevResults, ok := handlers2.Handlers(handlers).Handle(err.Previous, lang, handlers)
//	if ok {
//		switch asserted := prevResults.(type) {
//
//		case result2.Single:
//			return this.Merge(result, []result2.Single{asserted}), true
//
//		case []result2.Single:
//			return this.Merge(result, asserted), true
//
//		case []string:
//			result.Messages = append(result.Messages, asserted...)
//			return []result2.Single{result}, true
//
//		case string:
//			result.Messages = append(result.Messages, asserted)
//			return []result2.Single{result}, true
//
//		default:
//			result.Messages = append(result.Messages, fmt.Sprint(asserted))
//			return []result2.Single{result}, true
//		}
//
//	}
//
//	result.Messages = append(result.Messages, err.Previous.Error())
//	return []result2.Single{result}, true
//
//}

//func (this *Validator) Merge(result result2.Single, subs []result2.Single) []result2.Single {
//
//	results := []result2.Single{
//		result,
//	}
//
//	for _, sub := range subs {
//		sub.Keys = append(arrutil.CloneSlice(result.Keys), sub.Keys...)
//		results = append(results, sub)
//	}
//
//	return results
//}
