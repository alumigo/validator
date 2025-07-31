package result

import (
	"github.com/samber/lo"
)

type Results []*Result

func (this Results) ToMapSlice() []map[string][]string {

	return lo.Map(this, func(item *Result, _ int) map[string][]string {
		return item.ToMapSlice()
	})
}

func (this Results) ToMap(separator string) map[string][]string {

	results := make(map[string][]string, len(this))

	for _, result := range this {
		for key, val := range result.ToMap(separator) {
			results[key] = val
		}
	}

	return results
}
