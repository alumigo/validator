package validator

const BooleanName = "Boolean"

type Boolean struct {
	Boolean bool
	ComposeTargetT[bool]
	ComposeValidatable[bool]
	ComposeValidate[bool]
}

func NewBoolean(boolean bool) *Boolean {

	result := &Boolean{
		Boolean: boolean,
	}

	result.ComposeValidatable.ComposeValidatorT = result
	result.ComposeValidate.ComposeValidatorT = result

	return result
}

func (receiver *Boolean) Name() string {
	return BooleanName
}

func (receiver *Boolean) ValidateT(data bool) error {

	if receiver.Boolean == data {

		return nil
	}

	return NewErrorValidator(
		receiver,
		data,
		nil,
	)

}
