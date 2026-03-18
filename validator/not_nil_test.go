package validator

import (
	"testing"

	"github.com/aeralia/validator/errors"
	"github.com/stretchr/testify/assert"
)

func TestNotNil(t *testing.T) {

	str := "hello"

	tests := []struct {
		name      string
		validator *NotNil[string]
		param     *string
		error     error
	}{
		{
			name:      "success - non-nil pointer",
			validator: NewNotNil[string](),
			param:     &str,
			error:     nil,
		},
		{
			name:      "fail - nil pointer",
			validator: NewNotNil[string](),
			param:     nil,
			error:     errors.NewValidator(NewNotNil[string](), (*string)(nil), nil, nil),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.validator.ValidateT(tc.param)
			assert.Equal(t, tc.error, err)
		})
	}
}

func TestNotNilWithValue(t *testing.T) {

	innerValidator := NewNotEmpty[string]()
	empty := ""
	nonEmpty := "hello"

	tests := []struct {
		name      string
		validator *NotNil[string]
		param     *string
		wantErr   bool
	}{
		{
			name:      "success - non-nil with valid inner value",
			validator: NewNotNilWithValue[string](innerValidator),
			param:     &nonEmpty,
			wantErr:   false,
		},
		{
			name:      "fail - nil pointer",
			validator: NewNotNilWithValue[string](innerValidator),
			param:     nil,
			wantErr:   true,
		},
		{
			name:      "fail - non-nil with invalid inner value",
			validator: NewNotNilWithValue[string](innerValidator),
			param:     &empty,
			wantErr:   true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.validator.ValidateT(tc.param)
			if tc.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestNotNilProperty(t *testing.T) {
	assert.Equal(t, "NotNil", NewNotNil[string]().Name())
}
