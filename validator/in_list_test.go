package validator

import (
	"testing"

	"github.com/alumigo/validator/errors"
	"github.com/stretchr/testify/assert"
)

func TestInList(t *testing.T) {

	tests := []struct {
		name      string
		validator ValidatorT[string]
		param     string
		error     error
	}{
		{
			name:      "success - value in list",
			validator: NewInList([]string{"a", "b", "c"}),
			param:     "a",
			error:     nil,
		},
		{
			name:      "success - last value in list",
			validator: NewInList([]string{"a", "b", "c"}),
			param:     "c",
			error:     nil,
		},
		{
			name:      "fail - value not in list",
			validator: NewInList([]string{"a", "b", "c"}),
			param:     "d",
			error:     errors.NewValidator(NewInList([]string{"a", "b", "c"}), "d", nil, nil),
		},
		{
			name:      "fail - empty list",
			validator: NewInList([]string{}),
			param:     "a",
			error:     errors.NewValidator(NewInList([]string{}), "a", nil, nil),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.validator.ValidateT(tc.param)
			assert.Equal(t, tc.error, err)
		})
	}
}

func TestInListProperty(t *testing.T) {
	assert.Equal(t, "InList", NewInList([]string{}).Name())
}
