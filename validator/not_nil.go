package validator

import (
	validator_error "github.com/aeralia/validator/errors"
)

type NotNil[Type any] struct {
	Value ValidatorT[Type]

	ComposeValidator[*Type]
}

func NewNotNil[Type any]() *NotNil[Type] {

	return NewNotNilWithValue[Type](nil)
}

func NewNotNilWithValue[Type any](value ValidatorT[Type]) *NotNil[Type] {

	result := &NotNil[Type]{
		Value: value,
	}

	result.ComposeValidator = ComposeValidator[*Type]{
		ComposeValidatorT: result,
	}
	//result.ComposeValidatable = ComposeValidatable[*Type]{
	//	ComposeValidatorT: result,
	//}

	return result
}

func (receiver *NotNil[Type]) Name() string {
	return "NotNil"
}

func (receiver *NotNil[Type]) Validatable(value any) bool {

	if value == nil {
		return true
	}

	_, ok := value.(Type)
	return ok

	//return CallValidatorT[*Type](receiver, value)

}

//func (receiver *NotNil[Type]) Validate(value any) error {
//
//	//if len(receiver) == 0 {
//	//	return nil
//	//}
//
//	return CallValidatorT[Type](receiver, value)
//}

func (receiver *NotNil[Type]) Validate(value any) error {

	if value == nil {
		return receiver.ValidateT(nil)
	}

	return CallValidatorT[*Type](receiver, value)

}

func (receiver *NotNil[Type]) ValidateT(data *Type) error {

	if data == nil {

		return validator_error.NewValidator(
			receiver,
			data,
			nil,
			nil,
		)
	}

	if receiver.Value != nil {

		return receiver.Value.ValidateT(*data)
	}

	return nil

}
