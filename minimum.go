package validator

import (
	"github.com/alumigo/number"
)

const MinimumName = "Minimum"

type Minimum[Type number.Number] struct {
	Minimum   Type
	Exclusive bool

	ComposeTargetT[Type]
	ComposeValidatable[Type]
	ComposeValidate[Type]
}

func NewMinimum[Type number.Number](
	minimum Type,
	exclusive bool,
) *Minimum[Type] {

	result := &Minimum[Type]{
		Minimum:   minimum,
		Exclusive: exclusive,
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

	if !receiver.Exclusive && value == receiver.Minimum {
		return nil
	}

	return NewErrorValidator(
		receiver,
		value,
		nil,
	)

}
