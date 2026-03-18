package validator

import (
	"testing"

	errors2 "github.com/aeralia/errors/errors"
	"github.com/aeralia/validator/errors"
	"github.com/stretchr/testify/assert"
)

func TestStringLength(t *testing.T) {

	tests := []struct {
		name        string
		validator   ValidatorT[string]
		param       any
		validatable bool
		error       error
	}{
		{
			name:        "success - string length meets minimum",
			validator:   NewStringsLength(NewMinimum[int](3, false)),
			param:       "abc",
			validatable: true,
			error:       nil,
		},
		{
			name:        "success - string length exceeds minimum",
			validator:   NewStringsLength(NewMinimum[int](3, false)),
			param:       "abcdef",
			validatable: true,
			error:       nil,
		},
		{
			name:        "fail - string length below minimum",
			validator:   NewStringsLength(NewMinimum[int](3, false)),
			param:       "ab",
			validatable: true,
			error: errors.NewValidator(
				NewStringsLength(
					NewMinimum[int](3, false)),
				"ab",
				nil,
				errors.NewValidator(NewMinimum[int](3, false), 2, nil, nil),
			),
		},
		{
			name:        "success - empty string with zero minimum",
			validator:   NewStringsLength(NewMinimum[int](0, false)),
			param:       "",
			validatable: true,
			error:       nil,
		},
		{
			name:        "success - length within maximum",
			validator:   NewStringsLength(NewMaximum[int](5, false)),
			param:       "hello",
			validatable: true,
			error:       nil,
		},
		{
			name:        "fail - length exceeds maximum",
			validator:   NewStringsLength(NewMaximum[int](5, false)),
			param:       "toolong",
			validatable: true,
			error: errors.NewValidator(
				NewStringsLength(
					NewMaximum[int](5, false)),
				"toolong",
				nil,
				errors.NewValidator(NewMaximum[int](5, false), 7, nil, nil),
			),
		},
		{
			name:        "fail - wrong type",
			validator:   NewStringsLength(NewMaximum[int](5, false)),
			param:       1,
			validatable: false,
			error:       errors2.NewTypeFromValue("", 1, nil),
		},
	}

	for _, tc := range tests {

		t.Run(tc.name, func(t *testing.T) {

			validatable := tc.validator.Validatable(tc.param)
			assert.Equal(t, tc.validatable, validatable)

			err := tc.validator.Validate(tc.param)
			assert.Equal(t, tc.error, err)

			if !validatable {
				return
			}

			param, ok := tc.param.(string)
			if ok {
				err := tc.validator.ValidateT(param)
				assert.Equal(t, tc.error, err)
			}

		})
	}
}

func TestStringLengthProperty(t *testing.T) {
	v := NewStringsLength(NewMinimum[int](0, false))
	assert.Equal(t, "StringLength", v.Name())
}
