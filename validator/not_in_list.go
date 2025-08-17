package validator

import validator_error "github.com/aeralia/validator/errors"

type NotInList[Type ~string] struct {
	List []Type
}

func NewNotInList[Type ~string](list []Type) *NotInList[Type] {
	return &NotInList[Type]{
		List: list,
	}
}

func (receiver *NotInList[Type]) Name() string {
	return "NotInList"
}

func (receiver *NotInList[Type]) Validate(data Type) error {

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
	//	//validator_error.OptCode(validator_error.CodeNotInList),
	//	validator_error.OptValidator(receiver),
	//	validator_error.OptValue(data),
	//)

}
