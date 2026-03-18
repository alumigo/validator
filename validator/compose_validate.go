package validator

type ComposeValidate[Result any] struct {
	ComposeValidatorT[Result]
}

func (this *ComposeValidate[Type]) Validate(value any) error {

	return CallValidatorT[Type](this, value)

}

//func (this *ComposeValidator[Type]) Target() any {
//
//	var target Type
//	return target
//
//}
