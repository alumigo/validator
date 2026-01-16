package validator

import (
	"mime/multipart"

	validator_error "github.com/aeralia/validator/errors"
)

type FileHeaderLength struct {
	Length ValidatorT[int64]
	ComposeValidator[*multipart.FileHeader]
}

func NewFileHeaderLength(validator ValidatorT[int64]) *FileHeaderLength {

	result := &FileHeaderLength{
		Length: validator,
	}
	result.ComposeValidator = ComposeValidator[*multipart.FileHeader]{
		ComposeValidatorT: result,
	}

	return result
}

func (receiver *FileHeaderLength) Name() string {
	return "FileHeaderLength"
}

func (receiver *FileHeaderLength) ValidateT(data *multipart.FileHeader) (err error) {

	err = receiver.Length.ValidateT(data.Size)
	if err == nil {

		return nil
	}

	return validator_error.NewValidator(
		receiver,
		nil,
		nil,
		err,
	)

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

	//e := &err2.ValidatorT{}
	//e.PreviousError = []error{err}
	//return e
}
