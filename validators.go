package validator

import (
	"github.com/samber/lo"
)

type Validators []ValidatorAny

func (this Validators) Name() string {
	return "Validators"
}

func (this Validators) Length() int {

	return len(this)
}

func (this *Validators) AddValidators(convertibles []ValidatorAny) {

	*this = lo.Uniq(append(*this, convertibles...))
}

func (this Validators) Validators() []ValidatorAny {

	return this
}

func (this *Validators) SetValidators(convertibles []ValidatorAny) {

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

}
