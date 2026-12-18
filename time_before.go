package validator

import (
	"time"

	"github.com/alumigo/validator/errors"
)

const TimeBeforeName = "TimeBefore"

type TimeBefore struct {
	Time      time.Time
	Inclusive bool

	ComposeTarget[time.Time]
	ComposeValidatable[time.Time]
	ComposeValidate[time.Time]
}

// NewTimeBefore
// NewTimeBefore(before).validate(after)
func NewTimeBefore(
	timeBefore time.Time,
	inclusive bool,
) *TimeBefore {

	result := &TimeBefore{
		Time:      timeBefore,
		Inclusive: inclusive,
	}

	result.ComposeValidate.ComposeValidator = result

	return result
}

func (this *TimeBefore) Name() string {

	return TimeBeforeName
}

func (this *TimeBefore) Validate(value time.Time) error {

	switch this.Time.Compare(value) {
	case -1:
		return nil
	case 0:
		if this.Inclusive {
			return nil
		}
	}

	return errors.NewValidator(this, value, nil)

}
