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

func (receiver Validators) Error() string {

	messages := lo.Map(receiver, func(item error, index int) string {
		return item.Error()
	})

	return strings.Join(messages, ",")
}
