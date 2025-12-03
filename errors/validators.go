package errors

import (
	"strings"

	"github.com/samber/lo"
)

type Validators []error

func NewValidators(errs []error) error {

	return Validators(errs).ToError()
}

func (receiver Validators) ToError() error {

	errs := lo.Filter(receiver, func(item error, _ int) bool {
		return item != nil
	})

	if len(errs) == 0 {
		return nil
	}
	return errs
}

//
//func (receiver Messages) Prepend(err error) error {
//
//	switch e := err.(type) {
//
//	case *Validator:
//		return append(Messages{e}, receiver...)
//
//	case Messages:
//		return append(e, receiver...)
//
//	default:
//		return receiver.Prepend(NewValidator(
//			OptPrevious(err),
//		))
//	}
//
//}
//
//func (receiver Messages) PrependKey(key string) {
//
//	for i, value := range receiver {
//
//		if value == nil {
//			continue
//		}
//
//		if val, ok := value.(Error); ok {
//
//			val.PrependKey(key)
//
//		} else {
//
//			receiver[i] = NewValidator(OptPrevious(value), OptKey(key))
//		}
//	}
//}

func (receiver Validators) Error() string {

	messages := lo.Map(receiver, func(item error, index int) string {
		return item.Error()
	})

	return strings.Join(messages, ",")
}

//
//func (receiver Messages) MergeResult(params []*result.Result) []*result.Result {
//
//	for i1 := range params {
//
//		if params[i1] == nil {
//			continue
//		}
//
//		for i2 := range params {
//
//			if i1 == i2 {
//				continue
//			}
//
//			if params[i2] == nil {
//				continue
//			}
//
//			if slices.Equal(params[i1].Keys, params[i2].Keys) {
//
//				params[i1].Messages = append(params[i1].Messages, params[i2].Messages...)
//				params[i2] = nil
//			}
//		}
//	}
//
//	return arrutil.TypeFilter(params, func(item *result.Result) bool {
//		return item != nil
//	})
//
//}

//func (receiver Messages) Translate(translator i18n.I18n[Code]) []result.Result {
//
//	errs := lo.TypeFilter(receiver, func(item error, index int) bool {
//		return item != nil
//	})
//
//	//wrapped := lo.Map(errs, func(item error, index int) Error {
//	//
//	//	if validatorError, ok := item.(Error); ok {
//	//		return validatorError
//	//	}
//	//
//	//	return NewValidator(OptPrevious(item)).(Error)
//	//})
//
//	results := lo.FlatMap(wrapped, func(item Error, index int) []result.Result {
//		return item.Translate(translator)
//	})
//
//	//return receiver.MergeResult(results)
//	return results
//}

//func (receiver Messages) Translate2(translator i18n.I18n[Code]) map[string][]string {
//
//}
