package validator

import (
	validator_error "github.com/aeralia/validator/errors"
)

type InList[Type ~string] struct {
	List []Type
	ComposeValidator[Type]
	ComposeValidatable[Type]
}

func NewInList[Type ~string](list []Type) *InList[Type] {

	result := &InList[Type]{
		List: list,
	}

	result.ComposeValidator = ComposeValidator[Type]{
		ComposeValidatorT: result,
	}
	result.ComposeValidatable = ComposeValidatable[Type]{
		ComposeValidatorT: result,
	}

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
	//return validator_error.NewValidator(
	//	//validator_error.OptCode(validator_error.CodeInList),
	//	validator_error.OptValidator(receiver),
	//	validator_error.OptValue(data),
	//)

}
