package result

import "strings"

type Result struct {
	Keys     []string
	Messages []string
}

func (this *Result) ToMapSlice() map[string][]string {

	return map[string][]string{
		"keys":     this.Keys,
		"messages": this.Messages,
	}
}

func (this *Result) ToMap(separator string) map[string][]string {

	return map[string][]string{
		strings.Join(this.Keys, separator): this.Messages,
	}
}
