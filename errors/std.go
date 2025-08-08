package errors

import (
	"github.com/aeralia/errors/errors"
	"github.com/aeralia/i18n/i18n"
	"github.com/aeralia/i18n/i18n2"
	"github.com/aeralia/validator/result"
	"github.com/aeralia/validator/validator"
)

type Std struct {
	errors.PreviousError
	Code      Code
	Keys      []string
	Value     any
	Expect    any
	Validator validator.Base
}

func NewStd(
	options ...Option,
) error {

	result := &Std{
		Keys: make([]string, 0, 2),
		Code: CodeUndefined,
	}

	for _, option := range options {
		option(result)
	}

	return result
}

func (receiver *Std) Prepend(err error) error {

	switch e := err.(type) {
	case *Std:
		return Errors{
			e,
			receiver,
		}
	case Errors:
		return e.Prepend(err)
	default:
		return receiver.Prepend(NewStd(
			OptPrevious(err),
		))
	}

}

func (receiver *Std) Error() string {

	return receiver.Code.String()
}

func (receiver *Std) PrependKey(key string) {

	keys := make([]string, 0, cap(receiver.Keys)+1)
	keys = append(keys, key)
	keys = append(keys, receiver.Keys...)
	receiver.Keys = keys
}

//func (receiver *Std) Translate(translator i18n.I18n[Code]) []*result.Result {
//
//	msg := translator.Translate(receiver.Code, receiver)
//
//	if len(msg) > 0 {
//		return []*result.Result{
//			{
//				Keys:     receiver.Keys,
//				Messages: []string{msg},
//			},
//		}
//	}
//
//	return nil
//
//}

func (receiver *Std) Translate(translator i18n2.I18n) any {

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
