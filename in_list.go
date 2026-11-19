package validator

import (
	"slices"

	"github.com/alumigo/validator/errors"
)

const InListName = "InList"

type InList[Type comparable] struct {
	List []Type

	ComposeTarget[Type]
	ComposeValidatable[Type]
	ComposeValidate[Type]
}

func NewInList[Type comparable](list []Type) *InList[Type] {

	result := &InList[Type]{
		List: slices.Clip(list),
	}

	result.ComposeValidatable.ComposeValidator = result
	result.ComposeValidate.ComposeValidator = result

	return result
}

func (receiver *InList[Type]) Name() string {
	return InListName
}

func (receiver *InList[Type]) Validate(data Type) error {

	for i := range receiver.List {

		if receiver.List[i] == data {

			return nil
		}
	}

	return errors.NewValidator(
		receiver,
		data,

		nil,
	)

}
