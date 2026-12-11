package validator

import "github.com/alumigo/validator/errors"

const NotNilName = "NotNil"

type NotNil[Type any] struct {
	ComposeTarget[*Type]

	Value Validators[Type]
}

func NewNotNil[Type any]() *NotNil[Type] {

	return NewNotNilWithValue[Type]()
}

func NewNotNilWithValue[Type any](value ...Validator[Type]) *NotNil[Type] {

	result := &NotNil[Type]{
		Value: value,
	}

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

	if len(receiver.Value) > 0 {

		return receiver.Value.Validate(*data)
	}

	return nil

}
