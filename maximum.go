package validator

import (
	"github.com/alumigo/number"
)

const MaximumName = "Maximum"

type Maximum[Type number.Number] struct {
	Maximum   Type
	Inclusive bool

	ComposeTargetT[Type]
	ComposeValidatable[Type]
	ComposeValidate[Type]
}

// NewMaximum
// returns a validator that checks whether a number does not exceed
// the given maximum.
//
// maximum: maximum number
//
// inclusive: inclusive flag
// example, with maximum = 10:
//   - inclusive = true: 10 valid
//   - inclusive = false: 10 invalid
func NewMaximum[Type number.Number](
	maximum Type,
	inclusive bool,
) *Maximum[Type] {

	result := &Maximum[Type]{
		Maximum:   maximum,
		Inclusive: inclusive,
	}

	result.ComposeValidatable.ComposeValidatorT = result
	result.ComposeValidate.ComposeValidatorT = result

	return result
}

func (receiver *Maximum[Type]) Name() string {

	return MaximumName
}

func (receiver *Maximum[Type]) ValidateT(value Type) error {

	if value < receiver.Maximum {
		return nil
	}

	if receiver.Inclusive && value == receiver.Maximum {
		return nil
	}

	return NewErrorValidator(
		receiver,
		value,
		nil,
	)

}
