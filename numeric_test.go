package validator

import (
	"testing"

	"github.com/alumigo/validator/errors"
	"github.com/stretchr/testify/assert"
)

func TestNumeric(t *testing.T) {

	tests := []struct {
		name      string
		validator Validator[string]
		param     string
		error     error
	}{
		{
			name:      "full - contain & match",
			validator: NewNumericContain(),
			param:     "01234567890",
			error:     nil,
		},
		{
			name:      "full - all & match",
			validator: NewNumericAll(),
			param:     "01234567890",
			error:     nil,
		},
		{
			name:      "full - contain & not match",
			validator: NewNumericNotContain(),
			param:     "abcde",
			error:     nil,
		},
		{
			name:      "full - all & not match",
			validator: NewNumericNotAll(),
			param:     "abcde",
			error:     nil,
		},
		{
			name:      "partial - contain & match",
			validator: NewNumericContain(),
			param:     "abc01234567890",
			error:     nil,
		},
		{
			name:      "partial - all & match",
			validator: NewNumericAll(),
			param:     "abc01234567890",
			error:     errors.NewValidator(NewNumericAll(), "abc01234567890", nil),
		},
		{
			name:      "partial - contain & not match",
			validator: NewNumericNotContain(),
			param:     "abc01234567890",
			error:     errors.NewValidator(NewNumericNotContain(), "abc01234567890", nil),
		},
		{
			name:      "partial - all & not match",
			validator: NewNumericNotAll(),
			param:     "abc01234567890",
			error:     nil,
		},
		{
			name:      "empty - contain & match",
			validator: NewNumericContain(),
			param:     "",
			error:     nil,
		},
		{
			name:      "empty - all & match",
			validator: NewNumericAll(),
			param:     "",
			error:     nil,
		},
		{
			name:      "empty - contain & not match",
			validator: NewNumericNotContain(),
			param:     "",
			error:     nil,
		},
		{
			name:      "empty - all & not match",
			validator: NewNumericNotAll(),
			param:     "",
			error:     nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.validator.Validate(tc.param)
			assert.Equal(t, tc.error, err)
		})
	}
}

func TestNumericProperty(t *testing.T) {
	//assert.Equal(t, "Numeric", NewNumeric[int](0, false).Name())
}
