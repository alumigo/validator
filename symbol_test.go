package validator

import (
	"testing"

	"github.com/alumigo/validator/errors"
	"github.com/stretchr/testify/assert"
)

func TestSymbol(t *testing.T) {

	tests := []struct {
		name      string
		validator Validator[string]
		param     string
		error     error
	}{
		{
			name:      "full - contain & match",
			validator: NewSymbolContain(),
			param:     "!@#$%^&*()-=_+<>,./?;:'\"'",
			error:     nil,
		},
		{
			name:      "full - all & match",
			validator: NewSymbolAll(),
			param:     "!@#$%^&*()-=_+<>,./?;:'\"'",
			error:     nil,
		},
		{
			name:      "full - contain & not match",
			validator: NewSymbolNotContain(),
			param:     "abcde",
			error:     nil,
		},
		{
			name:      "full - all & not match",
			validator: NewSymbolNotAll(),
			param:     "abcde",
			error:     nil,
		},
		{
			name:      "partial - contain & match",
			validator: NewSymbolContain(),
			param:     "abc!@#$%^&*()-=_+<>,./?;:'\"'",
			error:     nil,
		},
		{
			name:      "partial - all & match",
			validator: NewSymbolAll(),
			param:     "abc!@#$%^&*()-=_+<>,./?;:'\"'",
			error:     errors.NewValidator(NewSymbolAll(), "abc!@#$%^&*()-=_+<>,./?;:'\"'", nil),
		},
		{
			name:      "partial - contain & not match",
			validator: NewSymbolNotContain(),
			param:     "abc!@#$%^&*()-=_+<>,./?;:'\"'",
			error:     errors.NewValidator(NewSymbolNotContain(), "abc!@#$%^&*()-=_+<>,./?;:'\"'", nil),
		},
		{
			name:      "partial - all & not match",
			validator: NewSymbolNotAll(),
			param:     "abc!@#$%^&*()-=_+<>,./?;:'\"'",
			error:     nil,
		},
		{
			name:      "empty - contain & match",
			validator: NewSymbolContain(),
			param:     "",
			error:     nil,
		},
		{
			name:      "empty - all & match",
			validator: NewSymbolAll(),
			param:     "",
			error:     nil,
		},
		{
			name:      "empty - contain & not match",
			validator: NewSymbolNotContain(),
			param:     "",
			error:     nil,
		},
		{
			name:      "empty - all & not match",
			validator: NewSymbolNotAll(),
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

func TestSymbolProperty(t *testing.T) {
	//assert.Equal(t, "Symbol", NewSymbol[int](0, false).Name())
}
