package validator

import (
	"mime/multipart"

	validator_error "github.com/aeralia/validator/errors"
)

type FileHeaderLength struct {
	Length Validator[int64]
}

func NewFileHeaderLength(validator Validator[int64]) *FileHeaderLength {
	return &FileHeaderLength{
		Length: validator,
	}
}

func (receiver *FileHeaderLength) Name() string {
	return "FileHeaderLength"
}

func (receiver *FileHeaderLength) Validate(data *multipart.FileHeader) (err error) {

	err = receiver.Length.Validate(data.Size)
	if err == nil {

		return nil
	}

	return validator_error.NewValidator(func(v *validator_error.Validator) {
		v.Validator = receiver
		v.Previous = err
	})

	//return validator_error.NewValidator(
	//	//validator_error.OptCode(validator_error.CodeFileHeaderLength),
	//	validator_error.OptValidator(receiver),
	//	validator_error.OptPrevious(err),
	//)

	//return err2.NewValidator(
	//	err2.OptCode(err2.CodeSliceLength),
	//	err2.OptValidator(receiver),
	//	err2.OptPrevious(err),
	//)

	//e := &err2.Validator{}
	//e.PreviousError = []error{err}
	//return e
}
