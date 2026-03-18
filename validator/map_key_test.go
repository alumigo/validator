package validator

import (
	"testing"

	"github.com/aeralia/errors/errors"
	"github.com/stretchr/testify/assert"
)

func TestMapKey(t *testing.T) {

	notEmpty := NewNotEmpty[string]()

	tests := []struct {
		name      string
		validator ValidatorT[map[string]int]
		param     map[string]int
		wantErr   bool
	}{
		{
			name:      "success - all keys valid",
			validator: NewMapKey[map[string]int, string, int](notEmpty),
			param:     map[string]int{"a": 1, "b": 2},
			wantErr:   false,
		},
		{
			name:      "success - empty map",
			validator: NewMapKey[map[string]int, string, int](notEmpty),
			param:     map[string]int{},
			wantErr:   false,
		},
		{
			name:      "fail - one key invalid (empty string key)",
			validator: NewMapKey[map[string]int, string, int](notEmpty),
			param:     map[string]int{"a": 1, "": 2},
			wantErr:   true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.validator.ValidateT(tc.param)
			if tc.wantErr {
				errMap, ok := err.(errors.Map)
				assert.True(t, ok)
				assert.NotEmpty(t, errMap)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestMapKeyProperty(t *testing.T) {
	v := NewMapKey[map[string]int, string, int](NewNotEmpty[string]())
	assert.Equal(t, "MapKey", v.Name())
}
