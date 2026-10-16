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

//
//const StringLengthName = "StringLength"
//
//type StringLength struct {
//	Length ValidatorT[int]
//
//	ComposeTargetT[string]
//	ComposeValidatable[string]
//	ComposeValidate[string]
//}
//
//func NewStringsLength(validator ValidatorT[int]) *StringLength {
//
//	result := &StringLength{
//		Length: validator,
//	}
//
//	result.ComposeValidatable.ComposeValidatorT = result
//	result.ComposeValidate.ComposeValidatorT = result
//
//	return result
//}
//
//func (receiver *StringLength) Name() string {
//	return StringLengthName
//}
//
//func (receiver *StringLength) ValidateT(data string) (err error) {
//
//	err = receiver.Length.ValidateT(len(data))
//	if err == nil {
//
//		return nil
//	}
//
//	return NewErrorValidator(
//		receiver,
//		data,
//		err,
//	)
//
//}
