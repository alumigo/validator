package validator

import (
	"github.com/samber/lo"
)

type Validators []Validator

func (this Validators) Name() string {
	return "Validators"
}

func (this Validators) Length() int {

	return len(this)
}

func (this *Validators) AddValidators(convertibles []Validator) {

	*this = lo.Uniq(append(*this, convertibles...))
}

func (this Validators) Validators() []Validator {

	return this
}

func (this *Validators) SetValidators(convertibles []Validator) {

	*this = convertibles

}

func (this Validators) Validatable(data any) (ok bool) {

	for _, validator := range this {

		ok = validator.Validatable(data)
		if ok {
			return
		}
	}

	return
}

func (this Validators) Validate(value any) error {

	return ValidatorsValidate(this, value)

	//
	//length := len(this)
	//if length == 0 {
	//	return nil
	//}
	//
	//errs := make(errors.Errors, 0, length)
	//
	//for _, validator := range this {
	//
	//	ok := validator.Validatable(value)
	//	if !ok {
	//		continue
	//	}
	//
	//	err := validator.Validate(value)
	//	if err != nil {
	//		errs = append(errs, err)
	//	}
	//}
	//
	//if len(errs) > 0 {
	//
	//	if len(errs) == length {
	//
	//	}
	//
	//	return errs
	//}
	//
	//return nil

}

//
//func (receiver Validators) ValidateT(value Type) error {
//
//	length := len(receiver)
//	if length == 0 {
//		return nil
//	}
//
//	//errs := make(validator_error.Validators, 0, length)
//	errs := make(errors.Errors, 0, length)
//
//	for _, validator := range receiver {
//
//		err := validator.ValidateT(value)
//
//		if err != nil {
//			errs = append(errs, err)
//		}
//
//	}
//
//	if len(errs) > 0 {
//		return errs
//	}
//
//	return nil
//}
