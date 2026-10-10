package validator

type Callback[T any] struct {
	callback func(T) error
	name     string

	ComposeTargetT[T]
	ComposeValidatable[T]
	ComposeValidate[T]
}

func NewCallback[T any](name string, callback func(T) error) *Callback[T] {

	result := &Callback[T]{
		callback: callback,
		name:     name,
	}

	result.ComposeValidatable.ComposeValidatorT = result
	result.ComposeValidate.ComposeValidatorT = result

	return result
}

func (this *Callback[T]) Name() string {
	return this.name
}

func (this *Callback[T]) ValidateT(data T) error {

	return this.callback(data)

}
