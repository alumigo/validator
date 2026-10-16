package validator

import (
	"github.com/alumigo/errors"
)

const TypeName = "Type"

type Type[GeneralType any, SpecificType any] struct {
	ComposeTargetT[GeneralType]
	ComposeValidatable[GeneralType]
	ComposeValidate[GeneralType]
}

func NewType[GeneralType any, SpecificType any]() *Type[GeneralType, SpecificType] {

	result := &Type[GeneralType, SpecificType]{}

	result.ComposeValidatable.ComposeValidatorT = result
	result.ComposeValidate.ComposeValidatorT = result

	return result
}

func (receiver *Type[GeneralType, SpecificType]) Name() string {
	return TypeName
}

func (receiver *Type[GeneralType, SpecificType]) ValidateT(data GeneralType) error {

	_, ok := any(data).(SpecificType)
	if ok {
		return nil
	}

	var specific SpecificType

	return NewErrorValidator(
		receiver,
		data,
		errors.NewTypeFromValue(specific, data),
	)

}
