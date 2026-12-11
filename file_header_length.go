package validator

import (
	"mime/multipart"

	"github.com/alumigo/validator/errors"
)

const FileHeaderLengthName = "FileHeaderLength"

type FileHeaderLength struct {
	Length Validators[int64]

	ComposeTarget[*multipart.FileHeader]
	ComposeValidatable[*multipart.FileHeader]
	ComposeValidate[*multipart.FileHeader]
}

func NewFileHeaderLength(validator ...Validator[int64]) *FileHeaderLength {

	result := &FileHeaderLength{
		Length: validator,
	}

	result.ComposeValidatable.ComposeValidator = result
	result.ComposeValidate.ComposeValidator = result

	return result
}

func (receiver *FileHeaderLength) Name() string {

	return FileHeaderLengthName
}

func (receiver *FileHeaderLength) Validate(data *multipart.FileHeader) (err error) {

	err = receiver.Length.Validate(data.Size)
	if err != nil {
		return errors.NewValidator(receiver, data, err)
	}

	return nil
}
