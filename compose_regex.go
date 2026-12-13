package validator

import (
	"regexp"

	"github.com/alumigo/validator/errors"
)

type ComposeRegex struct {
	ComposeTarget[string]
	ComposeValidatable[string]

	Validator ValidatorAny
	Contain   bool
	Match     bool
	RxContain *regexp.Regexp
	RxAll     *regexp.Regexp
}

func (this *ComposeRegex) Validate(value string) error {

	if len(value) == 0 {
		return nil
	}

	switch this.Contain {

	case true:

		if this.RxContain.MatchString(value) == this.Match {
			return nil
		}

	case false:

		if this.RxAll.MatchString(value) == this.Match {
			return nil
		}
	}

	return errors.NewValidator(this.Validator, value, nil)

}
