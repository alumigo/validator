package validator

import (
	"testing"

	"github.com/alumigo/validator/errors"
	"github.com/stretchr/testify/assert"
)

func TestLowerCase(t *testing.T) {

	tests := []struct {
		name      string
		validator Validator[string]
		param     string
		error     error
	}{
		{
			name:      "full - contain & match",
			validator: NewLowerCaseContain(),
			param:     "abcde",
			error:     nil,
		},
		{
			name:      "full - all & match",
			validator: NewLowerCaseAll(),
			param:     "abcde",
			error:     nil,
		},
		{
			name:      "full - contain & not match",
			validator: NewLowerCaseNotContain(),
			param:     "ABCDE",
			error:     nil,
		},
		{
			name:      "full - all & not match",
			validator: NewLowerCaseNotAll(),
			param:     "ABCDE",
			error:     nil,
		},
		{
			name:      "partial - contain & match",
			validator: NewLowerCaseContain(),
			param:     "ABCDEabc",
			error:     nil,
		},
		{
			name:      "partial - all & match",
			validator: NewLowerCaseAll(),
			param:     "ABCDEabc",
			error:     errors.NewValidator(NewLowerCaseAll(), "ABCDEabc", nil),
		},
		{
			name:      "partial - contain & not match",
			validator: NewLowerCaseNotContain(),
			param:     "ABCDEabc",
			error:     errors.NewValidator(NewLowerCaseNotContain(), "ABCDEabc", nil),
		},
		{
			name:      "partial - all & not match",
			validator: NewLowerCaseNotAll(),
			param:     "ABCDEabc",
			error:     nil,
		},
		{
			name:      "empty - contain & match",
			validator: NewLowerCaseContain(),
			param:     "",
			error:     nil,
		},
		{
			name:      "empty - all & match",
			validator: NewLowerCaseAll(),
			param:     "",
			error:     nil,
		},
		{
			name:      "empty - contain & not match",
			validator: NewLowerCaseNotContain(),
			param:     "",
			error:     nil,
		},
		{
			name:      "empty - all & not match",
			validator: NewLowerCaseNotAll(),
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

func TestLowerCaseProperty(t *testing.T) {
	//assert.Equal(t, "LowerCase", NewLowerCase[int](0, false).Name())
}
