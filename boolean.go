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

	result.ComposeValidatable.ComposeValidator = result
	result.ComposeValidate.ComposeValidator = result

	return result
}

func (receiver *Boolean) Name() string {
	return BooleanName
}

func (receiver *Boolean) Validate(data bool) error {

	if receiver.Boolean == data {

		return nil
	}

	return NewErrorValidator(
		receiver,
		data,
		nil,
	)

}
