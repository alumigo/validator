package validator

import (
	"github.com/aeralia/errors/errors"
	validator_error "github.com/aeralia/validator/errors"
)

type Validators[Type any] []Validator[Type]

func (receiver Validators[Type]) Name() string {
	return "GetValidators"
}

func (receiver Validators[Type]) Validate(value Type) error {

	length := len(receiver)
	if length == 0 {
		return nil
	}

	errs := make(validator_error.Validators, 0, length)

	for _, validator := range receiver {

		Err := validator.Validate(value)

		if Err == nil {
			continue
		}

		validatorError, ok := errors.As[*validator_error.Validator](Err)

		if ok {

			errs = append(errs, validatorError)

		} else {

			errs = append(errs, validator_error.NewValidator(func(v *validator_error.Validator) {
				v.Validator = validator_error.NewName("error")
				v.Value = value
				v.Previous = Err
			}))

			//errs = append(errs, validator_error.NewValidator(
			//	validator_error.OptValue(value),
			//	validator_error.OptPrevious(Err),
			//))
		}

	}

	if len(errs) > 0 {
		return errs
	}

	return nil
}
