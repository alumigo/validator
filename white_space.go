package validator

import (
	"regexp"
)

const WhiteSpaceName = "WhiteSpace"

var WhiteSpaceContainRx = regexp.MustCompile(`[[:space:]]+`)
var WhiteSpaceRx = regexp.MustCompile(`^[[:space:]]+$`)

type WhiteSpace struct {
	ComposeRegex
	ComposeValidate[string]
}

func NewWhiteSpaceContain() *WhiteSpace {

	return NewWhiteSpace(true, true)
}

func NewWhiteSpaceAll() *WhiteSpace {

	return NewWhiteSpace(false, true)
}

func NewWhiteSpaceNotContain() *WhiteSpace {

	return NewWhiteSpace(true, false)
}

func NewWhiteSpaceNotAll() *WhiteSpace {

	return NewWhiteSpace(false, false)
}

func NewWhiteSpace(contain bool, match bool) *WhiteSpace {

	result := &WhiteSpace{}

	result.ComposeRegex.Validator = result
	result.ComposeRegex.Contain = contain
	result.ComposeRegex.Match = match
	result.ComposeRegex.RxContain = WhiteSpaceContainRx
	result.ComposeRegex.RxAll = WhiteSpaceRx
	result.ComposeValidate.ComposeValidator = result

	return result
}

func (this *WhiteSpace) Name() string {

	return WhiteSpaceName
}
