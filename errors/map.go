package errors

import (
	"github.com/aeralia/errors/errorss"
)

func Mapped(maps map[string]error) error {

	errors := make(Errors, 0, len(maps))

	for key, value := range maps {

		switch asserted := value.(type) {

		case nil:
			continue

		case Error:
			asserted.PrependKey(key)
			errors = append(errors, asserted)

		case errorss.ErrorsMap:
			if results, ok := Mapped(asserted).(Errors); ok {
				errors = append(errors, results...)
			}

		default:
			err := NewStd(OptPrevious(value), OptKey(key))
			errors = append(errors, err)
		}
	}

	if len(errors) > 0 {
		return errors
	}

	return nil
}
