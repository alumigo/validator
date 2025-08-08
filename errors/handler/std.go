package handler

import (
	"github.com/aeralia/errors/errors"
	"github.com/aeralia/errors/handler"
	"github.com/aeralia/i18n/i18n2"
	errors2 "github.com/aeralia/validator/errors"
	"golang.org/x/text/language"
)

type Std struct {
}

func (this *Std) HandleStd(err *errors2.Std, lang language.Tag, handlers []handler.Handler) (any, bool) {

	message := translator.Translate(receiver.Validator.Name(), receiver)

	result := map[string][]string{}
	result["key"] = append(result["key"], receiver.Keys...)
	result["message"] = append(result["key"], message)

	if receiver.Previous != nil {

		translatable, ok := receiver.Previous.(errors.Translatable)
		if ok {

			translated := translatable.Translate(translator)
			switch t := translated.(type) {
			case map[string][]string:
				for k, v := range t {
					result[k] = append(result[k], v...)
				}

			case map[string]string:
				for k, v := range t {
					result[k] = append(result[k], v)
				}
			}

		} else {

			result["message"] = append(result["message"], receiver.Previous.Error())
		}

	}

	return result
}
