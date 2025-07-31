package errors

import (
	"github.com/aeralia/errors/errors"
)

func As(e error) (result Error, ok bool) {

	return errors.As[Error](e)
}
