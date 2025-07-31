package errors

import (
	"github.com/aeralia/errors/errors"
	"github.com/aeralia/i18n/i18n"
	"github.com/aeralia/validator/result"
)

type Std struct {
	errors.PreviousError
	Code      Code
	Keys      []string
	Value     any
	Expect    any
	Validator any
}

func NewStd(
	options ...Option,
) error {

	result := &Std{
		Keys: make([]string, 0, 2),
		Code: CodeUndefined,
	}

	for _, option := range options {
		option(result)
	}

	return result
}

func (receiver *Std) Prepend(err error) error {

	switch e := err.(type) {
	case *Std:
		return Errors{
			e,
			receiver,
		}
	case Errors:
		return e.Prepend(err)
	default:
		return receiver.Prepend(NewStd(
			OptPrevious(err),
		))
	}

}

func (receiver *Std) Error() string {

	return receiver.Code.String()
}

func (receiver *Std) PrependKey(key string) {

	keys := make([]string, 0, cap(receiver.Keys)+1)
	keys = append(keys, key)
	keys = append(keys, receiver.Keys...)
	receiver.Keys = keys
}

func (receiver *Std) Translate(translator i18n.I18n[Code]) []*result.Result {

	msg := translator.Translate(receiver.Code, receiver)

	if len(msg) > 0 {
		return []*result.Result{
			{
				Keys:     receiver.Keys,
				Messages: []string{msg},
			},
		}
	}

	return nil

}

func (receiver *Std) Translate2(translator i18n.I18n[Code]) map[string][]string {

}
