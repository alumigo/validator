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
		error     error
	}{
		{
			name:      "success - length matches minimum",
			validator: NewMapLength[map[string]int, string, int](NewMinimum[int](1, false)),
			param:     map[string]int{"a": 1},
			error:     nil,
		},
		{
			name:      "success - length exceeds minimum",
			validator: NewMapLength[map[string]int, string, int](NewMinimum[int](1, false)),
			param:     map[string]int{"a": 1, "b": 2},
			error:     nil,
		},
		{
			name:      "fail - length below minimum",
			validator: NewMapLength[map[string]int, string, int](NewMinimum[int](2, false)),
			param:     map[string]int{"a": 1},
			error: errors.NewValidator(
				NewMapLength[map[string]int, string, int](NewMinimum[int](2, false)),
				map[string]int{"a": 1},
				nil,
				errors.NewValidator(NewMinimum[int](2, false), 1, nil, nil),
			),
		},
		{
			name:      "success - empty map with zero minimum",
			validator: NewMapLength[map[string]int, string, int](NewMinimum[int](0, false)),
			param:     map[string]int{},
			error:     nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.validator.ValidateT(tc.param)
			assert.Equal(t, tc.error, err)
		})
	}
}

func TestMapLengthProperty(t *testing.T) {
	v := NewMapLength[map[string]int, string, int](NewMinimum[int](0, false))
	assert.Equal(t, "MapLength", v.Name())
}
