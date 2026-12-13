package validator

import (
	"testing"

	"github.com/alumigo/validator/errors"
	"github.com/stretchr/testify/assert"
)

func TestUpperCase(t *testing.T) {

	tests := []struct {
		name      string
		validator Validator[string]
		param     string
		error     error
	}{
		{
			name:      "full - contain & match",
			validator: NewUpperCaseContain(),
			param:     "ABCDE",
			error:     nil,
		},
		{
			name:      "full - all & match",
			validator: NewUpperCaseAll(),
			param:     "ABCDE",
			error:     nil,
		},
		{
			name:      "full - contain & not match",
			validator: NewUpperCaseNotContain(),
			param:     "abcde",
			error:     nil,
		},
		{
			name:      "full - all & not match",
			validator: NewUpperCaseNotAll(),
			param:     "abcde",
			error:     nil,
		},
		{
			name:      "partial - contain & match",
			validator: NewUpperCaseContain(),
			param:     "abcABCDE",
			error:     nil,
		},
		{
			name:      "partial - all & match",
			validator: NewUpperCaseAll(),
			param:     "abcABCDE",
			error:     errors.NewValidator(NewUpperCaseAll(), "abcABCDE", nil),
		},
		{
			name:      "partial - contain & not match",
			validator: NewUpperCaseNotContain(),
			param:     "abcABCDE",
			error:     errors.NewValidator(NewUpperCaseNotContain(), "abcABCDE", nil),
		},
		{
			name:      "partial - all & not match",
			validator: NewUpperCaseNotAll(),
			param:     "abcABCDE",
			error:     nil,
		},
		{
			name:      "empty - contain & match",
			validator: NewUpperCaseContain(),
			param:     "",
			error:     nil,
		},
		{
			name:      "empty - all & match",
			validator: NewUpperCaseAll(),
			param:     "",
			error:     nil,
		},
		{
			name:      "empty - contain & not match",
			validator: NewUpperCaseNotContain(),
			param:     "",
			error:     nil,
		},
		{
			name:      "empty - all & not match",
			validator: NewUpperCaseNotAll(),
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

func TestUpperCaseProperty(t *testing.T) {
	//assert.Equal(t, "UpperCase", NewUpperCase[int](0, false).Name())
}
