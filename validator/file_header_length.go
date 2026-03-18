package validator

import (
	"mime/multipart"

	validator_error "github.com/aeralia/validator/errors"
)

type FileHeaderLength struct {
	Length ValidatorT[int64]
	//ComposeValidator[*multipart.FileHeader]
	//ComposeValidatable[*multipart.FileHeader]

	ComposeTargetT[*multipart.FileHeader]
	ComposeValidatable[*multipart.FileHeader]
	ComposeValidate[*multipart.FileHeader]
}

func NewFileHeaderLength(validator ValidatorT[int64]) *FileHeaderLength {

	result := &FileHeaderLength{
		Length: validator,
	}

	result.ComposeValidatable.ComposeValidatorT = result
	result.ComposeValidate.ComposeValidatorT = result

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

}
