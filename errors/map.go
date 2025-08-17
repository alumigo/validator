package errors

import (
	"fmt"
	"strings"

	"github.com/samber/lo"
)

type Map map[string]error

func (receiver Map) Error() string {

	messages := lo.MapToSlice(receiver, func(key string, value error) string {
		return fmt.Sprintf("%s: %s", key, value.Error())
	})

	return strings.Join(messages, ",")

}
