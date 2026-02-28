package validator

import "github.com/aeralia/errors/errors"

func ValidatorsValidate[V Validator](this []V, value any) error {

	length := len(this)
	if length == 0 {
		return nil
	}

	errs := make(errors.Errors, 0, length)

	for _, validator := range this {

		ok := validator.Validatable(value)
		if !ok {
			continue
		}

		err := validator.Validate(value)
		if err != nil {
			errs = append(errs, err)
		}
	}

	if len(errs) > 0 {

		return errs
	}

	return nil

}
