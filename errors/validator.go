package errors

import (
	"github.com/aeralia/errors/errors"
)

type Validator struct {
	errors.PreviousError
	Value     any
	Expect    any
	Validator Named
}

func NewValidator(
	validator Named,
	value any,
	expect any,
	previous error,
	// options ...Config,
) error {

	result := &Validator{
		Validator: validator,
		Value:     value,
		Expect:    expect,
		PreviousError: errors.PreviousError{
			Previous: previous,
		},
	}
	//option(result)

	//for _, option := range options {
	//	option(result)
	//}

	return result
}

//
//func NewValidatorFromErrorKey(key string, err error) error {
//
//	switch e := err.(type) {
//	case *Validator:
//		return e
//	case Map:
//		return e.ToErrors()
//	case Messages:
//		return e
//	default:
//		return &Validator{
//			//Keys:      keys,
//			Validator: NewName("error"),
//			PreviousError: errors.PreviousError{
//				Previous: err,
//			},
//		}
//	}
//}
//
//func NewValidatorFromError(err error) error {
//
//	switch e := err.(type) {
//	case *Validator:
//		return e
//	case Map:
//		return e.ToErrors()
//	case Messages:
//		return e
//	default:
//		return &Validator{
//			//Keys:      keys,
//			Validator: NewName("error"),
//			PreviousError: errors.PreviousError{
//				Previous: err,
//			},
//		}
//	}
//}

//func (receiver *Validator) Prepend(err error) error {
//
//	switch e := err.(type) {
//	case *Validator:
//		return Messages{
//			e,
//			receiver,
//		}
//	case Messages:
//		return e.Prepend(err)
//	default:
//		return receiver.Prepend(NewValidator(
//			OptPrevious(err),
//		))
//	}
//
//}

func (receiver *Validator) Error() string {

	return receiver.Validator.Name()
}

//func (receiver *Validator) PrependKey(key string) {
//
//	keys := make([]string, 0, cap(receiver.Keys)+1)
//	keys = append(keys, key)
//	keys = append(keys, receiver.Keys...)
//	receiver.Keys = keys
//}
//
//func (receiver *Validator) Translate(
//	translator i18n.I18n[string],
//	handlers []handler.HandlerT,
//) []result.Result {
//
//	msg := translator.Translate(receiver.Validator.Named(), receiver)
//
//	if len(msg) == 0 {
//		return nil
//
//	}
//
//	res := result.Result{
//		Keys:     receiver.Keys,
//		Messages: []string{msg},
//	}
//
//	prevResults, ok := handlers2.Handlers(handlers).HandleT(receiver.Previous, lang, handlers)
//
//	if !ok {
//
//		res.Messages = append(res.Messages, receiver.Previous.Error())
//		return []result.Result{res}
//
//	}
//	switch asserted := prevResults.(type) {
//
//	//case result.Result:
//	//	return this.Merge(result, []result2.Result{asserted}), true
//	//
//	//case []result.Result:
//	//	return this.Merge(result, asserted), true
//
//	case []string:
//		res.Messages = append(res.Messages, asserted...)
//		return []result.Result{res}
//
//	case string:
//		res.Messages = append(res.Messages, asserted)
//		return []result.Result{res}
//
//	default:
//		res.Messages = append(res.Messages, fmt.Sprint(asserted))
//		return []result.Result{res}
//	}
//
//}

//
//func (receiver *Validator) Translate(translator i18n2.I18n) any {
//
//	message := translator.Translate(receiver.Validator.Named(), receiver)
//
//	result := map[string][]string{}
//	result["key"] = append(result["key"], receiver.Keys...)
//	result["message"] = append(result["key"], message)
//
//	if receiver.Previous != nil {
//
//		translatable, ok := receiver.Previous.(errors.Translatable)
//		if ok {
//
//			translated := translatable.Translate(translator)
//			switch t := translated.(type) {
//			case map[string][]string:
//				for k, v := range t {
//					result[k] = append(result[k], v...)
//				}
//
//			case map[string]string:
//				for k, v := range t {
//					result[k] = append(result[k], v)
//				}
//			}
//
//		} else {
//
//			result["message"] = append(result["message"], receiver.Previous.Error())
//		}
//
//	}
//
//	return result
//}
