package validator

import (
	validator_error "github.com/aeralia/validator/errors"
)

type Any[Type any] struct {
	Expected  Type
	Validator Base[Type]
}

func NewAny[Type any](
	validator Base[Type],
) *Any[Type] {
	return &Any[Type]{
		Validator: validator,
	}
}

func (this *Any[Type]) Unwrap() any {

	return this.Validator
}

func (this *Any[Type]) Validate(value any) error {

	asserted, ok := value.(Type)
	if ok {
		return this.Validator.Validate(asserted)
	}

	return validator_error.NewStd(
		validator_error.OptCode(validator_error.CodeType),
		validator_error.OptValidator(this),
		validator_error.OptValue(value),
	)

}
