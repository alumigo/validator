package validator

import (
	"testing"

	"github.com/aeralia/validator/errors"
	"github.com/stretchr/testify/assert"
)

func TestNotInList(t *testing.T) {

	tests := []struct {
		name      string
		validator ValidatorT[string]
		param     string
		error     error
	}{
		{
			name:      "success - value found in list",
			validator: NewNotInList([]string{"a", "b", "c"}),
			param:     "a",
			error:     nil,
		},
		{
			name:      "success - last value found in list",
			validator: NewNotInList([]string{"a", "b", "c"}),
			param:     "c",
			error:     nil,
		},
		{
			name:      "fail - value not found in list",
			validator: NewNotInList([]string{"a", "b", "c"}),
			param:     "d",
			error:     errors.NewValidator(NewNotInList([]string{"a", "b", "c"}), "d", nil, nil),
		},
		{
			name:      "fail - empty list",
			validator: NewNotInList([]string{}),
			param:     "x",
			error:     errors.NewValidator(NewNotInList([]string{}), "x", nil, nil),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.validator.ValidateT(tc.param)
			assert.Equal(t, tc.error, err)
		})
	}
}

func TestNotInListProperty(t *testing.T) {
	assert.Equal(t, "NotInList", NewNotInList([]string{}).Name())
}
