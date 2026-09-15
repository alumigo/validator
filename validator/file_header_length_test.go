package validator

import (
	"mime/multipart"
	"testing"

	"github.com/alumigo/validator/errors"
	"github.com/stretchr/testify/assert"
)

func TestFileHeaderLength(t *testing.T) {

	minValidator := NewMinimum[int64](1, false)

	tests := []struct {
		name      string
		validator ValidatorT[*multipart.FileHeader]
		param     *multipart.FileHeader
		error     error
	}{
		{
			name:      "success - size meets minimum",
			validator: NewFileHeaderLength(minValidator),
			param:     &multipart.FileHeader{Size: 10},
			error:     nil,
		},
		{
			name:      "success - size equals minimum",
			validator: NewFileHeaderLength(minValidator),
			param:     &multipart.FileHeader{Size: 1},
			error:     nil,
		},
		{
			name:      "fail - size below minimum",
			validator: NewFileHeaderLength(minValidator),
			param:     &multipart.FileHeader{Size: 0},
			error: errors.NewValidator(
				NewFileHeaderLength(minValidator),
				nil,
				nil,
				errors.NewValidator(minValidator, int64(0), nil, nil),
			),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.validator.ValidateT(tc.param)
			assert.Equal(t, tc.error, err)
		})
	}
}

func TestFileHeaderLengthProperty(t *testing.T) {
	v := NewFileHeaderLength(NewMinimum[int64](0, false))
	assert.Equal(t, "FileHeaderLength", v.Name())
}
