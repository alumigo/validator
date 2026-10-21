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

	result.ComposeValidatable.ComposeValidator = result
	result.ComposeValidate.ComposeValidator = result

	return result
}

func (this *Callback[T]) Name() string {

	return CallbackName
}

func (this *Callback[T]) Validate(data T) error {

	return this.callback(data)

}
