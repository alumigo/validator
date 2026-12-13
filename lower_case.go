package validator

import (
	"regexp"
)

const LowerCaseName = "LowerCase"

var LowerCaseContainRx = regexp.MustCompile(`[[:lower:]]+`)
var LowerCaseRx = regexp.MustCompile(`^[[:lower:]]+$`)

type LowerCase struct {
	ComposeRegex
	ComposeValidate[string]
}

func NewLowerCaseContain() *LowerCase {

	return NewLowerCase(true, true)
}

func NewLowerCaseAll() *LowerCase {

	return NewLowerCase(false, true)
}

func NewLowerCaseNotContain() *LowerCase {

	return NewLowerCase(true, false)
}

func NewLowerCaseNotAll() *LowerCase {

	return NewLowerCase(false, false)
}

func NewLowerCase(contain bool, match bool) *LowerCase {

	result := &LowerCase{}

	result.ComposeRegex.Validator = result
	result.ComposeRegex.Contain = contain
	result.ComposeRegex.Match = match
	result.ComposeRegex.RxContain = LowerCaseContainRx
	result.ComposeRegex.RxAll = LowerCaseRx
	result.ComposeValidate.ComposeValidator = result

	return result
}

func (this *LowerCase) Name() string {

	return LowerCaseName
}
