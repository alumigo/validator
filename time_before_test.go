package validator

import (
	"testing"
	"time"

	"github.com/alumigo/validator/errors"
	"github.com/stretchr/testify/assert"
)

func TestTimeBeforeProperty(t *testing.T) {
	v := NewTimeBefore(time.Now(), false)
	assert.Equal(t, "TimeBefore", v.Name())
}

func TestTimeBefore(t *testing.T) {

	now := time.Now()

	tests := []struct {
		name      string
		validator Validator[time.Time]
		param     time.Time
		error     error
	}{
		{
			name:      "success - equal, inclusive",
			validator: NewTimeBefore(now, true),
			param:     now,
			error:     nil,
		},
		{
			name:      "fail - equal, exclusive",
			validator: NewTimeBefore(now, true),
			param:     now,
			error:     nil,
		},
		{
			name:      "success - after",
			validator: NewTimeBefore(now, false),
			param:     now.Add(-time.Second),
			error:     errors.NewValidator(NewTimeBefore(now, false), now.Add(-time.Second), nil),
		},
		{
			name:      "fail - before",
			validator: NewTimeBefore(now, false),
			param:     now.Add(time.Second),
			error:     nil,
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
