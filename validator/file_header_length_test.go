package validator

import (
	"mime/multipart"
	"testing"

	"github.com/aeralia/validator/errors"
	"github.com/stretchr/testify/assert"
)

func TestFileHeaderLength(t *testing.T) {

	minValidator := NewMinimum[int64](1, false)

	tests := []struct {
		name      string
		validator ValidatorT[*multipart.FileHeader]
		param     *multipart.FileHeader
		wantErr   bool
	}{
		{
			name:      "success - size meets minimum",
			validator: NewFileHeaderLength(minValidator),
			param:     &multipart.FileHeader{Size: 10},
			wantErr:   false,
		},
		{
			name:      "success - size equals minimum",
			validator: NewFileHeaderLength(minValidator),
			param:     &multipart.FileHeader{Size: 1},
			wantErr:   false,
		},
		{
			name:      "fail - size below minimum",
			validator: NewFileHeaderLength(minValidator),
			param:     &multipart.FileHeader{Size: 0},
			wantErr:   true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.validator.ValidateT(tc.param)
			if tc.wantErr {
				validatorErr, ok := err.(*errors.Validator)
				assert.True(t, ok)
				assert.NotNil(t, validatorErr)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestFileHeaderLengthProperty(t *testing.T) {
	v := NewFileHeaderLength(NewMinimum[int64](0, false))
	assert.Equal(t, "FileHeaderLength", v.Name())
}
