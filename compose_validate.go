package validator

type ComposeValidate[Result any] struct {
	ComposeValidator[Result]
}

func (this *ComposeValidate[Type]) ValidateAny(value any) error {

	return CallValidatorT[Type](this, value)

}
