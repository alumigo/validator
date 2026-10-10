package validator

import (
	"strings"

	"github.com/samber/lo"
)

type ErrorValidators []error

func NewErrorValidators(errs []error) error {

	return ErrorValidators(errs).ToError()
}

func (receiver ErrorValidators) ToError() error {

	errs := lo.Filter(receiver, func(item error, _ int) bool {
		return item != nil
	})

	if len(errs) == 0 {
		return nil
	}
	return errs
}

func (receiver ErrorValidators) Error() string {

	messages := lo.Map(receiver, func(item error, index int) string {
		return item.Error()
	})

	return strings.Join(messages, ",")
}
