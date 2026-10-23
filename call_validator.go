package validator

import (
	"github.com/alumigo/errors"
)

func CallValidator[Type any](validator ComposeValidator[Type], value any) error {

	asserted, ok := value.(Type)
	if ok {
		return validator.Validate(asserted)
	}

	var t Type
	return errors.NewTypeFromValue(t, value)

}
