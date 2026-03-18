package validator

import (
	"testing"

	"github.com/aeralia/validator/errors"
	"github.com/stretchr/testify/assert"
)

func TestNotEmpty(t *testing.T) {

	tests := []struct {
		name      string
		validator ValidatorT[string]
		param     string
		error     error
	}{
		{
			name:      "success - non-empty string",
			validator: NewNotEmpty[string](),
			param:     "hello",
			error:     nil,
		},
		{
			name:      "fail - empty string",
			validator: NewNotEmpty[string](),
			param:     "",
			error:     errors.NewValidator(NewNotEmpty[string](), "", nil, nil),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.validator.ValidateT(tc.param)
			assert.Equal(t, tc.error, err)
		})
	}
}

func TestNotEmptyInt(t *testing.T) {

	tests := []struct {
		name      string
		validator ValidatorT[int]
		param     int
		error     error
	}{
		{
			name:      "success - non-zero int",
			validator: NewNotEmpty[int](),
			param:     1,
			error:     nil,
		},
		{
			name:      "fail - zero int",
			validator: NewNotEmpty[int](),
			param:     0,
			error:     errors.NewValidator(NewNotEmpty[int](), 0, nil, nil),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.validator.ValidateT(tc.param)
			assert.Equal(t, tc.error, err)
		})
	}
}

func TestNotEmptyProperty(t *testing.T) {
	assert.Equal(t, "NotEmpty", NewNotEmpty[string]().Name())
}
