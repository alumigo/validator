package validator

import (
	"testing"

	errors2 "github.com/alumigo/errors"
	"github.com/alumigo/validator/errors"
	"github.com/stretchr/testify/assert"
)

func TestStringLength(t *testing.T) {

	tests := []struct {
		name        string
		validator   Validator[string]
		param       any
		validatable bool
		error       error
	}{
		{
			name:        "success - string length meets minimum",
			validator:   NewStringsLength(NewMinimum[int](3, true)),
			param:       "abc",
			validatable: true,
			error:       nil,
		},
		{
			name:        "success - string length exceeds minimum",
			validator:   NewStringsLength(NewMinimum[int](3, true)),
			param:       "abcdef",
			validatable: true,
			error:       nil,
		},
		{
			name:        "fail - string length below minimum",
			validator:   NewStringsLength(NewMinimum[int](3, true)),
			param:       "ab",
			validatable: true,
			error: errors.NewValidator(
				NewStringsLength(
					NewMinimum[int](3, true)),
				"ab",
				errors.NewValidator(NewMinimum[int](3, true), 2, nil),
			),
		},
		{
			name:        "success - empty string with zero minimum",
			validator:   NewStringsLength(NewMinimum[int](0, true)),
			param:       "",
			validatable: true,
			error:       nil,
		},
		{
			name:        "success - length within maximum",
			validator:   NewStringsLength(NewMaximum[int](5, true)),
			param:       "hello",
			validatable: true,
			error:       nil,
		},
		{
			name:        "fail - length exceeds maximum",
			validator:   NewStringsLength(NewMaximum[int](5, true)),
			param:       "toolong",
			validatable: true,
			error: errors.NewValidator(
				NewStringsLength(
					NewMaximum[int](5, true)),
				"toolong",
				errors.NewValidator(NewMaximum[int](5, true), 7, nil),
			),
		},
		{
			name:        "fail - wrong type",
			validator:   NewStringsLength(NewMaximum[int](5, true)),
			param:       1,
			validatable: false,
			error:       errors2.NewTypeFromValue("", 1),
		},
	}

	for _, tc := range tests {

		t.Run(tc.name, func(t *testing.T) {

			validatable := tc.validator.Validatable(tc.param)
			assert.Equal(t, tc.validatable, validatable)

			err := tc.validator.ValidateAny(tc.param)
			assert.Equal(t, tc.error, err)

			if !validatable {
				return
			}

			param, ok := tc.param.(string)
			if ok {
				err := tc.validator.Validate(param)
				assert.Equal(t, tc.error, err)
			}

		})
	}
}

func TestStringLengthProperty(t *testing.T) {
	v := NewStringsLength(NewMinimum[int](0, false))
	assert.Equal(t, "Length", v.Name())
}
