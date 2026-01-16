package validator

import (
	"github.com/aeralia/errors/errors"
)

type ComposeValidator[Result any] struct {
	ComposeValidatorT[Result]
}

func (this *ComposeValidator[Type]) Validate(value any) error {

	asserted, ok := value.(Type)
	if ok {
		return this.ComposeValidatorT.ValidateT(asserted)
	}

	var t Type
	return errors.NewTypeFromValue(t, value, nil)

	//return& validator_error.ValidatorT(
	//	//validator_error.OptCode(validator_error.CodeType),
	//	validator_error.OptValidator(this),
	//	validator_error.OptValue(value),
	//)

}
