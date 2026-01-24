package validator

import (
	"github.com/aeralia/errors/errors"
	validator_error "github.com/aeralia/validator/errors"
)

type Type[GeneralType any, SpecificType any] struct {
	ComposeValidator[GeneralType]
	ComposeValidatable[GeneralType]
}

func NewType[GeneralType any, SpecificType any]() *Type[GeneralType, SpecificType] {

	result := &Type[GeneralType, SpecificType]{}

	result.ComposeValidator = ComposeValidator[GeneralType]{
		ComposeValidatorT: result,
	}
	result.ComposeValidatable = ComposeValidatable[GeneralType]{
		ComposeValidatorT: result,
	}
	return result
}

func (receiver *Type[GeneralType, SpecificType]) Name() string {
	return "Type"
}

func (receiver *Type[GeneralType, SpecificType]) ValidateT(data GeneralType) error {

	_, ok := any(data).(SpecificType)
	if ok {
		return nil
	}

	var specific SpecificType

	return validator_error.NewValidator(
		receiver,
		data,
		nil,
		errors.NewTypeFromValue(specific, data, nil),
	)

}
