package validator

import (
	"github.com/samber/lo"
)

type ValidatorsAny []ValidatorAny

func (this ValidatorsAny) Name() string {
	return "ValidatorsAny"
}

func (this ValidatorsAny) Length() int {

	return len(this)
}

func (this ValidatorsAny) Target() any {

	return nil

}

func (this *ValidatorsAny) AddAny(convertibles ...ValidatorAny) {

	*this = lo.Uniq(append(*this, convertibles...))
}

func (this ValidatorsAny) Validators() []ValidatorAny {

	return this
}

func (this *ValidatorsAny) SetAny(convertibles ...ValidatorAny) {

	*this = convertibles

}

func (this ValidatorsAny) Validatable(data any) (ok bool) {

	for _, validator := range this {

		ok = validator.Validatable(data)
		if ok {
			return
		}
	}

	return
}

func (this ValidatorsAny) ValidateAny(value any) error {

	return ValidatorsValidate(this, value)

}
