package validator

import (
	"regexp"
)

const SymbolName = "Symbol"

var SymbolContainRx = regexp.MustCompile(`[[:punct:]]+`)
var SymbolRx = regexp.MustCompile(`^[[:punct:]]+$`)

type Symbol struct {
	ComposeRegex
	ComposeValidate[string]
}

func NewSymbolContain() *Symbol {

	return NewSymbol(true, true)
}

func NewSymbolAll() *Symbol {

	return NewSymbol(false, true)
}

func NewSymbolNotContain() *Symbol {

	return NewSymbol(true, false)
}

func NewSymbolNotAll() *Symbol {

	return NewSymbol(false, false)
}

func NewSymbol(contain bool, match bool) *Symbol {

	result := &Symbol{}

	result.ComposeRegex.Validator = result
	result.ComposeRegex.Contain = contain
	result.ComposeRegex.Match = match
	result.ComposeRegex.RxContain = SymbolContainRx
	result.ComposeRegex.RxAll = SymbolRx
	result.ComposeValidate.ComposeValidator = result

	return result
}

func (this *Symbol) Name() string {

	return SymbolName
}
