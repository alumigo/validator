package validator

import (
	"regexp"
)

const NumericName = "Numeric"

var NumericContainRx = regexp.MustCompile(`[0-9]+`)
var NumericRx = regexp.MustCompile(`^[0-9]+$`)

type Numeric struct {
	ComposeRegex

	ComposeValidate[string]
}

func NewNumericContain() *Numeric {

	return NewNumeric(true, true)
}

func NewNumericAll() *Numeric {

	return NewNumeric(false, true)
}

func NewNumericNotContain() *Numeric {

	return NewNumeric(true, false)
}

func NewNumericNotAll() *Numeric {

	return NewNumeric(false, false)
}

func NewNumeric(contain bool, match bool) *Numeric {

	result := &Numeric{}

	result.ComposeRegex.Validator = result
	result.ComposeRegex.Contain = contain
	result.ComposeRegex.Match = match
	result.ComposeRegex.RxContain = NumericContainRx
	result.ComposeRegex.RxAll = NumericRx
	result.ComposeValidate.ComposeValidator = result

	return result
}

func (this *Numeric) Name() string {

	return NumericName
}
