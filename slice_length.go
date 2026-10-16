package validator

type SliceLength[S ~[]E, E any] struct {
	*ComposeLength[*SliceLength[S, E], S, any, E]

	ComposeSliceValidatable[S, E]
	ComposeTargetT[S]
}

func NewSliceLength[S ~[]E, E any](validator ValidatorT[int]) *SliceLength[S, E] {

	result := &SliceLength[S, E]{}

	result.ComposeSliceValidatable.ComposeValidatorT = result
	result.ComposeLength = NewComposeLength[*SliceLength[S, E], S, any, E](result, validator)
	return result
}
