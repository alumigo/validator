package validator

type SliceLength[S ~[]E, E any] struct {
	*ComposeLength[*SliceLength[S, E], S, any, E]

	ComposeSliceValidatable[S, E]
	ComposeTarget[S]
}

func NewSliceLength[S ~[]E, E any](validator ...Validator[int]) *SliceLength[S, E] {

	result := &SliceLength[S, E]{}

	result.ComposeSliceValidatable.ComposeValidator = result
	result.ComposeLength = NewComposeLength[*SliceLength[S, E], S, any, E](result, validator...)
	return result
}
