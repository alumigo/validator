package validator

type ComposeValidator[Result any] struct {
	ComposeValidatorT[Result]
}

func (this *ComposeValidator[Type]) Validate(value any) error {

	return CallValidatorT[Type](this, value)

}

func (this *ComposeValidator[Type]) Target() any {

	var target Type
	return target

}
