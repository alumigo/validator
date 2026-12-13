package validator

type ComposeValidatable[Result any] struct {
}

func (receiver *ComposeValidatable[Type]) Validatable(data any) (ok bool) {

	_, ok = data.(Type)
	return
}
