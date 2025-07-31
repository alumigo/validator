package errors

import (
	"github.com/aeralia/i18n/i18n"
	"github.com/aeralia/validator/result"
)

type Error interface {
	error
	Prepend(error) error
	PrependKey(string)
	Translate(translator i18n.I18n[Code]) []*result.Result
	//Translate2(translator i18n.I18n[Code]) map[string][]string
}
