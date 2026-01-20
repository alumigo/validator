package validator

import (
	validator_error "github.com/aeralia/validator/errors"
)

type Boolean struct {
	Boolean bool
	ComposeValidator[bool]
	ComposeValidatable[bool]
}

func NewBoolean(boolean bool) *Boolean {

	result := &Boolean{
		Boolean: boolean,
	}
	result.ComposeValidator = ComposeValidator[bool]{
		ComposeValidatorT: result,
	}
	result.ComposeValidatable = ComposeValidatable[bool]{
		ComposeValidatorT: result,
	}
	return result
}

func (receiver *Boolean) Name() string {
	return "Boolean"
}

func (receiver *Boolean) ValidateT(data bool) error {

	if receiver.Boolean == data {

		return nil
	}

	return validator_error.NewValidator(
		receiver,
		data,
		nil,
		nil,
	)

	//return &validator_error.ValidatorT{
	//	ValidatorT: receiver,
	//	reflectValue:     data,
	//}
	//(
	//	//validator_error.OptCode(validator_error.CodeBoolean),
	//	validator_error.OptValidator(receiver),
	//	validator_error.OptValue(data),
	//)
	//return validator_error.NewValidator(
	//	//validator_error.OptCode(validator_error.CodeBoolean),
	//	validator_error.OptValidator(receiver),
	//	validator_error.OptValue(data),
	//)

}
