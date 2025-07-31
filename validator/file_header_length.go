package validator

import (
	validator_error "github.com/aeralia/validator/errors"
	"mime/multipart"
)

type FileHeaderLength struct {
	Length Base[int64]
}

func NewFileHeaderLength(validator Base[int64]) *FileHeaderLength {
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

	return validator_error.NewStd(
		validator_error.OptCode(validator_error.CodeFileHeaderLength),
		validator_error.OptValidator(receiver),
		validator_error.OptPrevious(err),
	)

	//return err2.NewStd(
	//	err2.OptCode(err2.CodeSliceLength),
	//	err2.OptValidator(receiver),
	//	err2.OptPrevious(err),
	//)

	//e := &err2.Std{}
	//e.PreviousError = []error{err}
	//return e
}
