package validator

const NotInListName = "NotInList"

type NotInList[Type comparable] struct {
	List []Type

	ComposeTargetT[Type]
	ComposeValidatable[Type]
	ComposeValidate[Type]
}

func NewNotInList[Type comparable](list []Type) *NotInList[Type] {

	result := &NotInList[Type]{
		List: list,
	}

	result.ComposeValidatable.ComposeValidatorT = result
	result.ComposeValidate.ComposeValidatorT = result

	return result
}

func (this *NotInList[Type]) Name() string {
	return NotInListName
}

func (this *NotInList[Type]) ValidateT(data Type) error {

	for i := range this.List {

		if this.List[i] == data {

			return NewErrorValidator(this, data, nil)
		}
	}

	return nil

}
