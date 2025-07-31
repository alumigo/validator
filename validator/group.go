package validator

import (
	validator_error "github.com/aeralia/validator/errors"
)

type Group[Type any] struct {
	Validators func(Type) error
}

func NewGroup[Type any](validators func(Type) error) *Group[Type] {
	return &Group[Type]{
		Validators: validators,
	}
}

func (receiver *Group[Type]) Name() string {
	return "Group"
}

func (this *Group[Type]) Validate(value Type) error {

	errors := this.Validators(value)
	if errors == nil {
		return nil
	}

	validatorErr, ok := errors.(validator_error.Error)
	if !ok {
		validatorErr = validator_error.NewStd(
			validator_error.OptPrevious(errors),
		).(validator_error.Error)
	}

	err := validator_error.NewStd(
		validator_error.OptCode(validator_error.CodeGroupMap),
		validator_error.OptValue(value),
	)

	return validatorErr.Prepend(err)

}
