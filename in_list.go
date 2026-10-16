package validator

import (
	"slices"
)

const InListName = "InList"

type InList[Type comparable] struct {
	List []Type

	ComposeTargetT[Type]
	ComposeValidatable[Type]
	ComposeValidate[Type]
}

func NewInList[Type comparable](list []Type) *InList[Type] {

	result := &InList[Type]{
		List: slices.Clip(list),
	}

	result.ComposeValidatable.ComposeValidatorT = result
	result.ComposeValidate.ComposeValidatorT = result

	return result
}

func (receiver *InList[Type]) Name() string {
	return InListName
}

func (receiver *InList[Type]) ValidateT(data Type) error {

	for i := range receiver.List {

		if receiver.List[i] == data {

			return nil
		}
	}

	return NewErrorValidator(
		receiver,
		data,

		nil,
	)

}
