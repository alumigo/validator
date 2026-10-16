package validator

import (
	"github.com/alumigo/number"
)

const MinimumName = "Minimum"

type Minimum[Type number.Number] struct {
	Minimum   Type
	Inclusive bool

	ComposeTargetT[Type]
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

	result.ComposeValidatable.ComposeValidatorT = result
	result.ComposeValidate.ComposeValidatorT = result

	return result
}

func (receiver *Minimum[Type]) Name() string {
	return MinimumName
}

func (receiver *Minimum[Type]) ValidateT(value Type) error {

	if value > receiver.Minimum {
		return nil
	}

	if receiver.Inclusive && value == receiver.Minimum {
		return nil
	}

	return NewErrorValidator(
		receiver,
		value,
		nil,
	)

}
