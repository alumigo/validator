package validator

import validator_error "github.com/aeralia/validator/errors"

type NotInList[Type ~string] struct {
	List []Type

	ComposeValidator[Type]
	ComposeValidatable[Type]
}

func NewNotInList[Type ~string](list []Type) *NotInList[Type] {

	result := &NotInList[Type]{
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
	//return validator_error.NewValidator(
	//	//validator_error.OptCode(validator_error.CodeNotInList),
	//	validator_error.OptValidator(receiver),
	//	validator_error.OptValue(data),
	//)

}
