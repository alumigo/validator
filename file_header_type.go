package validator

import (
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"reflect"

	"github.com/alumigo/validator/errors"
)

const FileHeaderTypeName = "FileHeaderType"

type FileHeaderType struct {
	ContentType Validators[string]

	ComposeTarget[*multipart.FileHeader]
	ComposeValidatable[*multipart.FileHeader]
	ComposeValidate[*multipart.FileHeader]
}

func NewFileHeaderType(validator ...Validator[string]) *FileHeaderType {

	result := &FileHeaderType{
		ContentType: validator,
	}

	result.ComposeValidatable.ComposeValidator = result
	result.ComposeValidate.ComposeValidator = result

	return result
}

func (receiver *FileHeaderType) Name() string {

	return FileHeaderTypeName
}

func (receiver *FileHeaderType) Validate(fh *multipart.FileHeader) error {

	f, err := fh.Open()
	if err != nil {
		return errors.NewValidator(receiver, fh, err)
	}
	defer func() {
		closeErr := f.Close()
		if closeErr != nil {
			fmt.Println(fmt.Sprintf("%s error closing file, %s", reflect.TypeOf(receiver).String(), closeErr.Error()))
		}
	}()

	// TODO: USE SYNC POOL?
	buf := make([]byte, 512)
	_, err = f.Read(buf)
	if err != nil && err != io.EOF {
		return errors.NewValidator(receiver, fh, err)
	}

	contentType := http.DetectContentType(buf)
	err = receiver.ContentType.Validate(contentType)
	if err != nil {
		return errors.NewValidator(receiver, fh, err)
	}

	return nil
}
