package validator

import (
	"testing"
	"time"

	"github.com/alumigo/validator/errors"
	"github.com/stretchr/testify/assert"
)

func TestTimeAfterProperty(t *testing.T) {
	v := NewTimeAfter(time.Now(), false)
	assert.Equal(t, "TimeAfter", v.Name())
}

func TestTimeAfter(t *testing.T) {

	now := time.Now()

	tests := []struct {
		name      string
		validator Validator[time.Time]
		param     time.Time
		error     error
	}{
		{
			name:      "success - equal, inclusive",
			validator: NewTimeAfter(now, true),
			param:     now,
			error:     nil,
		},
		{
			name:      "fail - equal, exclusive",
			validator: NewTimeAfter(now, true),
			param:     now,
			error:     nil,
		},
		{
			name:      "success - after",
			validator: NewTimeAfter(now, false),
			param:     now.Add(-time.Second),
			error:     nil,
		},
		{
			name:      "fail - before",
			validator: NewTimeAfter(now, false),
			param:     now.Add(time.Second),
			error:     errors.NewValidator(NewTimeAfter(now, false), now.Add(time.Second), nil),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {

			err := tc.validator.ValidateAny(tc.param)
			assert.Equal(t, tc.error, err)

			err = tc.validator.Validate(tc.param)
			assert.Equal(t, tc.error, err)
		})
	}
}
