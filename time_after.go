package validator

import (
	"time"

	"github.com/alumigo/validator/errors"
)

const TimeAfterName = "TimeAfter"

type TimeAfter struct {
	Time      time.Time
	Inclusive bool

	ComposeTarget[time.Time]
	ComposeValidatable[time.Time]
	ComposeValidate[time.Time]
}

// NewTimeAfter
// NewTimeAfter(After).validate(after)
func NewTimeAfter(
	timeAfter time.Time,
	inclusive bool,
) *TimeAfter {

	result := &TimeAfter{
		Time:      timeAfter,
		Inclusive: inclusive,
	}

	result.ComposeValidate.ComposeValidator = result

	return result
}

func (this *TimeAfter) Name() string {

	return TimeAfterName
}

func (this *TimeAfter) Validate(value time.Time) error {

	switch this.Time.Compare(value) {
	case 1:
		return nil
	case 0:
		if this.Inclusive {
			return nil
		}
	}

	return errors.NewValidator(this, value, nil)

}
