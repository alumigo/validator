package validator

import (
	"testing"

	"github.com/aeralia/errors/errors"
	verrors "github.com/aeralia/validator/errors"
	"github.com/stretchr/testify/assert"
)

type myImpl struct{}

func (m *myImpl) DoSomething() {}

func TestType(t *testing.T) {

	tests := []struct {
		name      string
		validator ValidatorT[any]
		param     any
		error     error
	}{
		{
			name:      "success - value implements specific type",
			validator: NewType[any, *myImpl](),
			param:     &myImpl{},
			error:     nil,
		},
		{
			name:      "fail - value does not implement specific type",
			validator: NewType[any, *myImpl](),
			param:     "not a myImpl",
			error: verrors.NewValidator(
				NewType[any, *myImpl](),
				"not a myImpl",
				nil,
				errors.NewTypeFromValue((*myImpl)(nil), "not a myImpl", nil),
			),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.validator.ValidateT(tc.param)
			assert.Equal(t, tc.error, err)
		})
	}
}

func TestTypeProperty(t *testing.T) {
	v := NewType[any, *myImpl]()
	assert.Equal(t, "Type", v.Name())
}
