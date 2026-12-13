package validator

import (
	"regexp"
)

const UpperCaseName = "UpperCase"

var UpperCaseContainRx = regexp.MustCompile(`[[:upper:]]+`)
var UpperCaseRx = regexp.MustCompile(`^[[:upper:]]+$`)

type UpperCase struct {
	ComposeRegex
	ComposeValidate[string]
}

func NewUpperCaseContain() *UpperCase {

	return NewUpperCase(true, true)
}

func NewUpperCaseAll() *UpperCase {

	return NewUpperCase(false, true)
}

func NewUpperCaseNotContain() *UpperCase {

	return NewUpperCase(true, false)
}

func NewUpperCaseNotAll() *UpperCase {

	return NewUpperCase(false, false)
}

func NewUpperCase(contain bool, match bool) *UpperCase {

	result := &UpperCase{}

	result.ComposeRegex.Validator = result
	result.ComposeRegex.Contain = contain
	result.ComposeRegex.Match = match
	result.ComposeRegex.RxContain = UpperCaseContainRx
	result.ComposeRegex.RxAll = UpperCaseRx
	result.ComposeValidate.ComposeValidator = result

	return result
}

func (this *UpperCase) Name() string {

	return UpperCaseName
}
