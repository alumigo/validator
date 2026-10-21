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

	result.ComposeValidatable.ComposeValidator = result
	result.ComposeValidate.ComposeValidator = result

	return result
}

func (receiver *Type[GeneralType, SpecificType]) Name() string {
	return TypeName
}

func (receiver *Type[GeneralType, SpecificType]) Validate(data GeneralType) error {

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
