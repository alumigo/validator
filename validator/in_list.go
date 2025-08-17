package validator

import (
	validator_error "github.com/aeralia/validator/errors"
)

type InList[Type ~string] struct {
	List []Type
}

func NewInList[Type ~string](list []Type) *InList[Type] {
	return &InList[Type]{
		List: list,
	}
}

func (receiver *InList[Type]) Name() string {
	return "InList"
}

func (receiver *InList[Type]) Validate(data Type) error {

	for _, list := range receiver.List {

		if list == data {

			return nil
		}
	}

	return validator_error.NewValidator(func(v *validator_error.Validator) {
		v.Validator = receiver
		v.Value = data
	})
	//return validator_error.NewValidator(
	//	//validator_error.OptCode(validator_error.CodeInList),
	//	validator_error.OptValidator(receiver),
	//	validator_error.OptValue(data),
	//)

}
