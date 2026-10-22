package validator

import "github.com/alumigo/errors"

func ValidatorsValidate[V ValidatorAny](this []V, value any) error {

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

		err := validator.ValidateAny(value)
		if err != nil {
			errs = append(errs, err)
		}
	}

	switch len(errs) {
	case 0:
		return nil
	case 1:
		return errs[0]
	default:
		return nil
	}
}
