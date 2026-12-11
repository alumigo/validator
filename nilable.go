package validator

const NilableName = "Nilable"

type Nilable[Type any] struct {
	ComposeTarget[*Type]
	ComposeValidatable[*Type]

	Value Validators[Type]
}

func NewNilable[Type any](value ...Validator[Type]) *Nilable[Type] {

	result := &Nilable[Type]{
		Value: value,
	}

	result.ComposeValidatable.ComposeValidator = result

	return result
}

func (receiver *Nilable[Type]) Name() string {

	return NilableName
}

func (receiver *Nilable[Type]) ValidateAny(value any) error {

	if value == nil {
		return nil
	}

	return CallValidator[*Type](receiver, value)

}

func (receiver *Nilable[Type]) Validate(data *Type) error {

	if data == nil {

		return nil

	}

	return receiver.Value.Validate(*data)
}
