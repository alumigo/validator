package validator

import "github.com/alumigo/validator/errors"

const BooleanName = "Boolean"

type Boolean struct {
	Boolean bool
	ComposeTarget[bool]
	ComposeValidatable[bool]
	ComposeValidate[bool]
}

func NewBoolean(boolean bool) *Boolean {

	result := &Boolean{
		Boolean: boolean,
	}

	result.ComposeValidatable.ComposeValidator = result
	result.ComposeValidate.ComposeValidator = result

	return result
}

func (receiver *Boolean) Name() string {
	return BooleanName
}

func (receiver *Boolean) Validate(data bool) error {

	if receiver.Boolean == data {

		return nil
	}

	return errors.NewValidator(
		receiver,
		data,
		nil,
	)

}
