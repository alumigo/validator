package validator

type StringLengths struct {
	*ComposeLength[*StringLengths, string, any, any]

	ComposeTargetT[string]
	ComposeValidatable[string]
	ComposeValidate[string]
}

func NewStringsLength(validator ValidatorT[int]) *StringLengths {

	result := &StringLengths{}
	result.ComposeValidatable.ComposeValidatorT = result
	result.ComposeValidate.ComposeValidatorT = result

	result.ComposeLength = NewComposeLength[*StringLengths, string, any, any](result, validator)
	return result
}
