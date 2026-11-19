package message

import (
	"testing"

	"github.com/alumigo/function"
	"github.com/alumigo/translator"
	"github.com/alumigo/validator"
	"github.com/stretchr/testify/assert"
	"golang.org/x/text/language"
)

func TestAll(t *testing.T) {

	tests := []struct {
		name        string
		argLanguage []language.Tag
		argError    error
		resultValue any
		resultOk    any
		resultError any
	}{
		{
			name:        "Boolean( true",
			argLanguage: []language.Tag{language.English},
			argError:    validator.NewBoolean(true).ValidateAny(false),
			resultValue: "must a boolean true",
			resultOk:    true,
		},
		{
			name:        "InList",
			argLanguage: []language.Tag{language.English},
			argError:    validator.NewInList([]string{"A", "B"}).ValidateAny("C"),
			resultValue: "must one of A, B",
			resultOk:    true,
		},
		{
			name:        "SliceLength",
			argLanguage: []language.Tag{language.English},
			argError: validator.NewSliceLength[[]string](
				validator.NewMinimum[int](1, true),
			).ValidateAny([]string{}),
			resultValue: []any{
				"string[] length is invalid",
				"must greater or equal than '1', actual '0'.",
			},
			resultOk: true,
		},
		{
			name:        "Map",
			argLanguage: []language.Tag{language.English},
			argError: validator.NewMap[map[string]string](
				validator.NewInList([]string{"A", "B"}),
				validator.NewInList([]string{"A", "B"}),
			).ValidateAny(map[string]string{"1": "2"}),
			resultValue: map[string]interface{}{
				"1": []any{
					[]any{
						"key '1' is invalid.",
						"must one of A, B",
					},
					[]any{
						"value '2' is invalid.",
						"must one of A, B",
					},
				},
			},
			resultOk:    true,
			resultError: nil,
		},
		{
			name:        "Maximum",
			argLanguage: []language.Tag{language.English},
			argError:    validator.NewMaximum[int](5, true).ValidateAny(6),
			resultValue: "must lower or equal than '5', actual '6'.",
			resultOk:    true,
		},
		{
			name:        "Minimum",
			argLanguage: []language.Tag{language.English},
			argError:    validator.NewMinimum[int](5, true).ValidateAny(4),
			resultValue: "must greater or equal than '5', actual '4'.",
			resultOk:    true,
		},
		{
			name:        "NotEmpty",
			argLanguage: []language.Tag{language.English},
			argError:    validator.NewNotEmpty[int]().ValidateAny(0),
			resultValue: "must not empty",
			resultOk:    true,
		},
		{
			name:        "NotInList",
			argLanguage: []language.Tag{language.English},
			argError:    validator.NewNotInList([]string{"A", "B"}).ValidateAny("B"),
			resultValue: "must not one of A, B",
			resultOk:    true,
		},
		{
			name:        "NotNil",
			argLanguage: []language.Tag{language.English},
			argError:    validator.NewNotNil[*string]().ValidateAny(nil),
			resultValue: "must not empty",
			resultOk:    true,
		},
		{
			name:        "Slice",
			argLanguage: []language.Tag{language.English},
			argError: validator.NewSlice[[]string](
				validator.NewInList([]string{"A", "B"}),
			).ValidateAny([]string{"1"}),
			resultValue: map[string]any{
				"0": "must one of A, B",
			},
			resultOk:    true,
			resultError: nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {

			parents := translator.TranslatorsAny{}
			messages := function.ReturnOrPanic(All(&parents))
			parents = append(parents, messages...)

			result, ok, err := parents.TranslateAny(tc.argError, tc.argLanguage)
			assert.Equal(t, tc.resultError, err)
			assert.Equal(t, tc.resultOk, ok)
			assert.Equal(t, tc.resultValue, result)
		})
	}
}
