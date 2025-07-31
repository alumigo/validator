package validator

import (
	"github.com/aeralia/errors/errors"
	validator_error "github.com/aeralia/validator/errors"
)

type Validators[Type any] []Base[Type]

func (receiver Validators[Type]) Name() string {
	return "Validators"
}

func (receiver Validators[Type]) Validate(value Type) error {

	errs := make(validator_error.Errors, 0, len(receiver))

	for _, validator := range receiver {

		Err := validator.Validate(value)

		if Err == nil {
			continue
		}

		validatorError, ok := errors.As[*validator_error.Std](Err)

		if ok {

			errs = append(errs, validatorError)

		} else {

			errs = append(errs, validator_error.NewStd(
				validator_error.OptValue(value),
				validator_error.OptPrevious(Err),
			).(*validator_error.Std))
		}

	}

	if len(errs) > 0 {
		return errs
	}

	return nil
}
