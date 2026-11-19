package validator

import "github.com/alumigo/validator/errors"

const NotInListName = "NotInList"

type NotInList[Type comparable] struct {
	List []Type

	ComposeTarget[Type]
	ComposeValidatable[Type]
	ComposeValidate[Type]
}

func NewNotInList[Type comparable](list []Type) *NotInList[Type] {

	result := &NotInList[Type]{
		List: list,
	}

	result.ComposeValidatable.ComposeValidator = result
	result.ComposeValidate.ComposeValidator = result

	return result
}

func (this *NotInList[Type]) Name() string {
	return NotInListName
}

func (this *NotInList[Type]) Validate(data Type) error {

	for i := range this.List {

		if this.List[i] == data {

			return errors.NewValidator(this, data, nil)
		}
	}

	return nil

}
