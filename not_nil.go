package validator

import "github.com/alumigo/validator/errors"

const NotNilName = "NotNil"

type NotNil[Type any] struct {
	ComposeTarget[*Type]
	//ComposeValidatable[*Type]
	//ComposeValidate[*Type]

	Value Validator[Type]
}

func NewNotNil[Type any]() *NotNil[Type] {

	return NewNotNilWithValue[Type](nil)
}

func NewNotNilWithValue[Type any](value Validator[Type]) *NotNil[Type] {

	result := &NotNil[Type]{
		Value: value,
	}

	//result.ComposeValidatable.ComposeValidator = result
	//result.ComposeValidate.ComposeValidator = result

	return result
}

func (receiver *NotNil[Type]) Name() string {
	return NotNilName
}

func (receiver *NotNil[Type]) Validatable(value any) bool {

	if value == nil {
		return true
	}

	_, ok := value.(*Type)
	return ok

}

func (receiver *NotNil[Type]) ValidateAny(value any) error {

	if value == nil {
		return receiver.Validate(nil)
	}

	return CallValidator[*Type](receiver, value)

}

func (receiver *NotNil[Type]) Validate(data *Type) error {

	if data == nil {

		return errors.NewValidator(receiver, data, nil)
	}

	if receiver.Value != nil {

		return receiver.Value.Validate(*data)
	}

	return nil

}
