package validator

import (
	"github.com/aeralia/errors/errors"
)

func CallValidatorT[Type any](validator ComposeValidatorT[Type], value any) error {

	asserted, ok := value.(Type)
	if ok {
		return validator.ValidateT(asserted)
	}

	var t Type
	return errors.NewTypeFromValue(t, value, nil)

}
