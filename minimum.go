package validator

import (
	"github.com/alumigo/number"
	"github.com/alumigo/validator/errors"
)

const MinimumName = "Minimum"

type Minimum[Type number.Number] struct {
	Minimum   Type
	Inclusive bool

	ComposeTarget[Type]
	ComposeValidatable[Type]
	ComposeValidate[Type]
}

func NewMinimum[Type number.Number](
	minimum Type,
	inclusive bool,
) *Minimum[Type] {

	result := &Minimum[Type]{
		Minimum:   minimum,
		Inclusive: inclusive,
	}

	result.ComposeValidatable.ComposeValidator = result
	result.ComposeValidate.ComposeValidator = result

	return result
}

func (receiver *Minimum[Type]) Name() string {
	return MinimumName
}

func (receiver *Minimum[Type]) Validate(value Type) error {

	if value > receiver.Minimum {
		return nil
	}

	if receiver.Inclusive && value == receiver.Minimum {
		return nil
	}

	return errors.NewValidator(
		receiver,
		value,
		nil,
	)

}
