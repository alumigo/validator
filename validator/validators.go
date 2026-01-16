package validator

import (
	"github.com/aeralia/errors/errors"
)

type Validators[Type any] []ValidatorT[Type]

func (receiver Validators[Type]) Name() string {
	return "Validators"
}

func (receiver Validators[Type]) Validate(value any) error {

	return (&ComposeValidator[Type]{
		ComposeValidatorT: receiver,
	}).Validate(value)
}

func (receiver Validators[Type]) ValidateT(value Type) error {

	length := len(receiver)
	if length == 0 {
		return nil
	}

	//errs := make(validator_error.Validators, 0, length)
	errs := make(errors.Errors, 0, length)

	for _, validator := range receiver {

		err := validator.ValidateT(value)

		if err != nil {
			errs = append(errs, err)
		}

		//
		//validatorError, ok := errors.As[*validator_error.ValidatorT](Err)
		//
		//if ok {
		//
		//	errs = append(errs, validatorError)
		//
		//} else {
		//
		//	errs = append(errs, validator_error.NewValidator(
		//		validator_error.NewName("error"),
		//		value,
		//		nil,
		//		Err,
		//	))
		//
		//	//errs = append(errs, validator_error.NewValidator(
		//	//	validator_error.OptValue(value),
		//	//	validator_error.OptPrevious(Err),
		//	//))
		//}

	}

	if len(errs) > 0 {
		return errs
	}

	return nil
}
