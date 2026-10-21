package validator

const NotEmptyName = "NotEmpty"

type NotEmpty[Type comparable] struct {
	Empty Type

	ComposeTargetT[Type]
	ComposeValidatable[Type]
	ComposeValidate[Type]
}

func NewNotEmpty[Type comparable]() *NotEmpty[Type] {

	result := &NotEmpty[Type]{}

	result.ComposeValidatable.ComposeValidator = result
	result.ComposeValidate.ComposeValidator = result

	return result
}

func (receiver *NotEmpty[Type]) Name() string {
	return NotEmptyName
}

func (receiver *NotEmpty[Type]) Validate(data Type) error {

	if receiver.Empty != data {
		return nil
	}

	return NewErrorValidator(
		receiver,
		data,
		nil,
	)

}
