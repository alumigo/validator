package validator

import (
	"testing"

	"github.com/aeralia/validator/errors"
	"github.com/stretchr/testify/assert"
)

type myImpl struct{}

func (m *myImpl) DoSomething() {}

func TestType(t *testing.T) {

	tests := []struct {
		name      string
		validator ValidatorT[any]
		param     any
		wantErr   bool
	}{
		{
			name:      "success - value implements specific type",
			validator: NewType[any, *myImpl](),
			param:     &myImpl{},
			wantErr:   false,
		},
		{
			name:      "fail - value does not implement specific type",
			validator: NewType[any, *myImpl](),
			param:     "not a myImpl",
			wantErr:   true,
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

func TestTypeProperty(t *testing.T) {
	v := NewType[any, *myImpl]()
	assert.Equal(t, "Type", v.Name())
}
