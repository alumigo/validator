package validator

import (
	validator_error "github.com/aeralia/validator/errors"
)

type Boolean struct {
	Boolean bool
}

func NewBoolean(boolean bool) *Boolean {
	return &Boolean{
		Boolean: boolean,
	}
}

func (receiver *Boolean) Name() string {
	return "Boolean"
}

func (receiver *Boolean) Validate(data bool) error {

	if receiver.Boolean == data {
		return nil
	}

	return validator_error.NewStd(
		validator_error.OptCode(validator_error.CodeBoolean),
		validator_error.OptValidator(receiver),
		validator_error.OptValue(data),
	)

}
