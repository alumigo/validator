package validator

const CallbackName = "Callback"

type Callback[T any] struct {
	callback func(T) error

	ComposeTargetT[T]
	ComposeValidatable[T]
	ComposeValidate[T]
}

func NewCallback[T any](callback func(T) error) *Callback[T] {

	result := &Callback[T]{
		callback: callback,
	}

	result.ComposeValidatable.ComposeValidatorT = result
	result.ComposeValidate.ComposeValidatorT = result

	return result
}

func (this *Callback[T]) Name() string {

	return CallbackName
}

func (this *Callback[T]) ValidateT(data T) error {

	return this.callback(data)

}
