package errors

import (
	"fmt"
	"strings"

	"github.com/samber/lo"
)

type Map map[string]error

func NewMap(errs map[string]error) error {

	return Map(errs).ToError()
}

func (receiver Map) ToError() error {

	results := make(map[string]error, len(receiver))

	for key, err := range receiver {

		if err != nil {

			results[key] = err
		}
	}

	if len(results) == 0 {
		return nil
	}
	return Map(results)
}

func (receiver Map) Error() string {

	messages := lo.MapToSlice(receiver, func(key string, value error) string {
		return fmt.Sprintf("%s: %s", key, value.Error())
	})

	return strings.Join(messages, ",")

}
