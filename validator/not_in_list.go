package validator

import validator_error "github.com/alumigo/validator/errors"

type NotInList[Type comparable] struct {
	List []Type

	ComposeTargetT[Type]
	ComposeValidatable[Type]
	ComposeValidate[Type]
}

func NewNotInList[Type comparable](list []Type) *NotInList[Type] {

	result := &NotInList[Type]{
		List: list,
	}

	result.ComposeValidatable.ComposeValidatorT = result
	result.ComposeValidate.ComposeValidatorT = result

	return result
}

func (receiver *NotInList[Type]) Name() string {
	return "NotInList"
}

func (receiver *NotInList[Type]) ValidateT(data Type) error {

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
