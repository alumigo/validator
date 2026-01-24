package validator

import (
	"github.com/aeralia/errors/errors"
	"github.com/samber/lo"
)

type ValidatorsT[Type any] []ValidatorT[Type]

func (receiver ValidatorsT[Type]) Name() string {
	return "ValidatorsT"
}

func (receiver ValidatorsT[Type]) ValidatorLength() int {

	return len(receiver)
}

func (receiver ValidatorsT[Type]) Validate(value any) error {

	if len(receiver) == 0 {
		return nil
	}

	return CallValidatorT[Type](receiver, value)
}

//func (this ValidatorsT[Type]) FilterValidators(validators []Validator) []ValidatorT[Type] {
//
//	return arrutil.Map(validators, func(input Validator) (ValidatorT[Type], bool) {
//		asserted, ok := input.(ValidatorT[Type])
//		return asserted, ok
//	})
//
//}

func (this ValidatorsT[Type]) Validators() []Validator {

	return lo.Map(this, func(item ValidatorT[Type], _ int) Validator {
		return item
	})
}

func (this *ValidatorsT[Type]) AddValidators(convertibles []Validator) {

	*this = lo.Uniq(append(*this, FilterValidators[Type](convertibles)...))
}

func (this *ValidatorsT[Type]) AddValidatorsT(convertibles []ValidatorT[Type]) {

	*this = lo.Uniq(append(*this, convertibles...))
}

func (this *ValidatorsT[Type]) SetValidators(convertibles []Validator) {

	*this = FilterValidators[Type](convertibles)

}

func (receiver ValidatorsT[Type]) Validatable(data any) (ok bool) {

	_, ok = data.(Type)
	return
}

func (receiver ValidatorsT[Type]) ValidateT(value Type) error {

	length := len(receiver)
	if length == 0 {
		return nil
	}

	//errs := make(validator_error.ValidatorsT, 0, length)
	errs := make(errors.Errors, 0, length)

	for _, validator := range receiver {

		err := validator.ValidateT(value)

		if err != nil {
			errs = append(errs, err)
		}

		//
		//validatorError, ok := errors.As[*validator_error.ValidatorT](Err)
		//
		//if ok {
		//
		//	errs = append(errs, validatorError)
		//
		//} else {
		//
		//	errs = append(errs, validator_error.NewValidator(
		//		validator_error.NewName("error"),
		//		value,
		//		nil,
		//		Err,
		//	))
		//
		//	//errs = append(errs, validator_error.NewValidator(
		//	//	validator_error.OptValue(value),
		//	//	validator_error.OptPrevious(Err),
		//	//))
		//}

	}

	if len(errs) > 0 {
		return errs
	}

	return nil
}
