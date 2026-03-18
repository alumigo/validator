package validator

import (
	"testing"

	"github.com/aeralia/validator/errors"
	"github.com/stretchr/testify/assert"
)

func TestMapLength(t *testing.T) {

	tests := []struct {
		name      string
		validator ValidatorT[map[string]int]
		param     map[string]int
		wantErr   bool
	}{
		{
			name:      "success - length matches minimum",
			validator: NewMapLength[map[string]int, string, int](NewMinimum[int](1, false)),
			param:     map[string]int{"a": 1},
			wantErr:   false,
		},
		{
			name:      "success - length exceeds minimum",
			validator: NewMapLength[map[string]int, string, int](NewMinimum[int](1, false)),
			param:     map[string]int{"a": 1, "b": 2},
			wantErr:   false,
		},
		{
			name:      "fail - length below minimum",
			validator: NewMapLength[map[string]int, string, int](NewMinimum[int](2, false)),
			param:     map[string]int{"a": 1},
			wantErr:   true,
		},
		{
			name:      "success - empty map with zero minimum",
			validator: NewMapLength[map[string]int, string, int](NewMinimum[int](0, false)),
			param:     map[string]int{},
			wantErr:   false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.validator.ValidateT(tc.param)
			if tc.wantErr {
				validatorErr, ok := err.(*errors.Validator)
				assert.True(t, ok)
				assert.NotNil(t, validatorErr)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestMapLengthProperty(t *testing.T) {
	v := NewMapLength[map[string]int, string, int](NewMinimum[int](0, false))
	assert.Equal(t, "MapLength", v.Name())
}
