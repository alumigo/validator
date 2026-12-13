package validator

import (
	"testing"

	"github.com/alumigo/validator/errors"
	"github.com/stretchr/testify/assert"
)

func TestWhiteSpace(t *testing.T) {

	tests := []struct {
		name      string
		validator Validator[string]
		param     string
		error     error
	}{
		{
			name:      "full - contain & match",
			validator: NewWhiteSpaceContain(),
			param:     "\t\r\n ",
			error:     nil,
		},
		{
			name:      "full - all & match",
			validator: NewWhiteSpaceAll(),
			param:     "\t\n ",
			error:     nil,
		},
		{
			name:      "full - contain & not match",
			validator: NewWhiteSpaceNotContain(),
			param:     "abcde",
			error:     nil,
		},
		{
			name:      "full - all & not match",
			validator: NewWhiteSpaceNotAll(),
			param:     "abcde",
			error:     nil,
		},
		{
			name:      "partial - contain & match",
			validator: NewWhiteSpaceContain(),
			param:     "abc\t\r\n ",
			error:     nil,
		},
		{
			name:      "partial - all & match",
			validator: NewWhiteSpaceAll(),
			param:     "abc\t\r\n ",
			error:     errors.NewValidator(NewWhiteSpaceAll(), "abc\t\r\n ", nil),
		},
		{
			name:      "partial - contain & not match",
			validator: NewWhiteSpaceNotContain(),
			param:     "abc\t\r\n ",
			error:     errors.NewValidator(NewWhiteSpaceNotContain(), "abc\t\r\n ", nil),
		},
		{
			name:      "partial - all & not match",
			validator: NewWhiteSpaceNotAll(),
			param:     "abc\t\r\n ",
			error:     nil,
		},
		{
			name:      "empty - contain & match",
			validator: NewWhiteSpaceContain(),
			param:     "",
			error:     nil,
		},
		{
			name:      "empty - all & match",
			validator: NewWhiteSpaceAll(),
			param:     "",
			error:     nil,
		},
		{
			name:      "empty - contain & not match",
			validator: NewWhiteSpaceNotContain(),
			param:     "",
			error:     nil,
		},
		{
			name:      "empty - all & not match",
			validator: NewWhiteSpaceNotAll(),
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

func TestWhiteSpaceProperty(t *testing.T) {
	//assert.Equal(t, "WhiteSpace", NewWhiteSpace[int](0, false).Name())
}
