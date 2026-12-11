package validator

type StringLengths struct {
	*ComposeLength[*StringLengths, string, any, any]

	ComposeTarget[string]
	ComposeValidatable[string]
	ComposeValidate[string]
}

func NewStringsLength(validator ...Validator[int]) *StringLengths {

	result := &StringLengths{}
	result.ComposeValidatable.ComposeValidator = result
	result.ComposeValidate.ComposeValidator = result

	result.ComposeLength = NewComposeLength[*StringLengths, string, any, any](result, validator...)
	return result
}
