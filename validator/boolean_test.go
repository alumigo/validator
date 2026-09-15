package validator

import (
	"testing"

	"github.com/alumigo/validator/errors"
	"github.com/stretchr/testify/assert"
)

func TestBoolean(t *testing.T) {

	tests := []struct {
		name      string
		validator ValidatorT[bool]
		param     bool
		error     error
	}{

		{
			name:      "success true",
			validator: NewBoolean(true),
			param:     true,
			error:     nil,
		},
		{
			name:      "success false",
			validator: NewBoolean(false),
			param:     false,
			error:     nil,
		},
		{
			name:      "fail true",
			validator: NewBoolean(true),
			param:     false,
			error:     errors.NewValidator(NewBoolean(true), false, nil, nil),
		},
		{
			name:      "fail false",
			validator: NewBoolean(false),
			param:     true,
			error:     errors.NewValidator(NewBoolean(false), true, nil, nil),
		},
	}

	for _, tc := range tests {

		t.Run(tc.name, func(t *testing.T) {

			err := tc.validator.Validate(tc.param)
			assert.Equal(t, tc.error, err)

		})
	}
}

func TestBooleanProperty(t *testing.T) {

	assert.Equal(t, NewBoolean(false).Name(), "Boolean")

}
