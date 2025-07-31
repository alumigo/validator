package errors

import (
	"github.com/aeralia/i18n/i18n"
	"github.com/aeralia/validator/result"
	"github.com/gookit/goutil/arrutil"
	"github.com/samber/lo"

	"slices"
	"strings"
)

type Errors []error

func (receiver Errors) Prepend(err error) error {

	switch e := err.(type) {

	case *Std:
		return append(Errors{e}, receiver...)

	case Errors:
		return append(e, receiver...)

	default:
		return receiver.Prepend(NewStd(
			OptPrevious(err),
		))
	}

}

func (receiver Errors) PrependKey(key string) {

	for i, value := range receiver {

		if value == nil {
			continue
		}

		if val, ok := value.(Error); ok {

			val.PrependKey(key)

		} else {

			receiver[i] = NewStd(OptPrevious(value), OptKey(key))
		}
	}
}

func (receiver Errors) Error() string {

	messages := lo.Map(receiver, func(item error, index int) string {
		return item.Error()
	})

	return strings.Join(messages, ",")
}

func (receiver Errors) MergeResult(params []*result.Result) []*result.Result {

	for i1 := range params {

		if params[i1] == nil {
			continue
		}

		for i2 := range params {

			if i1 == i2 {
				continue
			}

			if params[i2] == nil {
				continue
			}

			if slices.Equal(params[i1].Keys, params[i2].Keys) {

				params[i1].Messages = append(params[i1].Messages, params[i2].Messages...)
				params[i2] = nil
			}
		}
	}

	return arrutil.Filter(params, func(item *result.Result) bool {
		return item != nil
	})

}

func (receiver Errors) Translate(translator i18n.I18n[Code]) []*result.Result {

	errs := lo.Filter(receiver, func(item error, index int) bool {
		return item != nil
	})

	wrapped := lo.Map(errs, func(item error, index int) Error {

		if validatorError, ok := item.(Error); ok {
			return validatorError
		}

		return NewStd(OptPrevious(item)).(Error)
	})

	results := lo.FlatMap(wrapped, func(item Error, index int) []*result.Result {
		return item.Translate(translator)
	})

	return receiver.MergeResult(results)
}

func (receiver Errors) Translate2(translator i18n.I18n[Code]) map[string][]string {

}
