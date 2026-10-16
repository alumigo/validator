package validator

import (
	"github.com/alumigo/number"
)

const MaximumName = "Maximum"

type Maximum[Type number.Number] struct {
	Maximum   Type
	Exclusive bool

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
// exclusive: exclusive flag
// example, with maximum = 10:
//   - exclusive = true: 9 is valid, 10 is invalid
//   - exclusive = false: 10 is valid, 11 is invalid
func NewMaximum[Type number.Number](
	maximum Type,
	exclusive bool,
) *Maximum[Type] {

	result := &Maximum[Type]{
		Maximum:   maximum,
		Exclusive: exclusive,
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

	if !receiver.Exclusive && value == receiver.Maximum {
		return nil
	}

	return NewErrorValidator(
		receiver,
		value,
		nil,
	)

}
