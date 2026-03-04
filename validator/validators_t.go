package validator

import (
	"github.com/aeralia/errors/errors"
	"github.com/samber/lo"
)

type ValidatorsT[Type any] []ValidatorT[Type]

func (this ValidatorsT[Type]) Name() string {
	return "ValidatorsT"
}

func (this ValidatorsT[Type]) Length() int {

	return len(this)
}

//func (this ValidatorsT[Type]) FilterValidators(validators []Validator) []ValidatorT[Type] {
//
//	return arrutil.Map(validators, func(input Validator) (ValidatorT[Type], bool) {
//		asserted, ok := input.(ValidatorT[Type])
//		return asserted, ok
//	})
//
//}

func (this *ValidatorsT[Type]) AddValidators(convertibles []Validator) {

	filtered := FiltersT[Type](convertibles, nil)
	*this = lo.Uniq(append(*this, filtered...))
}

func (this ValidatorsT[Type]) Validators() []Validator {

	return lo.Map(this, func(item ValidatorT[Type], _ int) Validator {
		return item
	})
}

func (this *ValidatorsT[Type]) SetValidators(convertibles []Validator) {

	filtered := FiltersT[Type](convertibles, nil)
	*this = filtered

}

func (this *ValidatorsT[Type]) AddValidatorsT(convertibles []ValidatorT[Type]) {

	*this = lo.Uniq(append(*this, convertibles...))
}

func (this ValidatorsT[Type]) Validatable(data any) (ok bool) {

	_, ok = data.(Type)
	return
}

func (this ValidatorsT[Type]) ValidateT(value Type) error {

	length := len(this)
	if length == 0 {
		return nil
	}

	errs := make(errors.Errors, 0, length)

	for _, validator := range this {

		err := validator.ValidateT(value)

		if err != nil {
			errs = append(errs, err)
		}
	}

	if len(errs) > 0 {
		return errs
	}

	return nil
}

func (this ValidatorsT[Type]) Validate(value any) error {

	return ValidatorsValidate(this, value)

	//if len(this) == 0 {
	//	return nil
	//}
	//
	//return CallValidatorT[Type](this, value)
}
