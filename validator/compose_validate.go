package validator

type ComposeValidate[Result any] struct {
	ComposeValidatorT[Result]
}

func (this *ComposeValidate[Type]) Validate(value any) error {

	return CallValidatorT[Type](this, value)

}
