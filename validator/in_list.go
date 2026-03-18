package validator

import (
	"slices"

	validator_error "github.com/aeralia/validator/errors"
)

type InList[Type comparable] struct {
	List []Type

	ComposeTargetT[Type]
	ComposeValidatable[Type]
	ComposeValidate[Type]
}

func NewInList[Type comparable](list []Type) *InList[Type] {

	result := &InList[Type]{
		List: slices.Clip(list),
	}

	result.ComposeValidatable.ComposeValidatorT = result
	result.ComposeValidate.ComposeValidatorT = result

	return result
}

func (receiver *InList[Type]) Name() string {
	return "InList"
}

func (receiver *InList[Type]) ValidateT(data Type) error {

	for _, list := range receiver.List {

		if list == data {

			return nil
		}
	}

	return validator_error.NewValidator(
		receiver,
		data,
		nil,
		nil,
	)

}
