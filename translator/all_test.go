package message

import (
	"testing"
	"time"

	translator2 "github.com/alumigo/errors/translator"
	"github.com/alumigo/function"
	"github.com/alumigo/translator"
	"github.com/alumigo/validator"
	"github.com/stretchr/testify/assert"
	"golang.org/x/text/language"
)

func TestAll(t *testing.T) {

	frozenTime := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name        string
		argLanguage []language.Tag
		argError    error
		resultValue any
		resultOk    any
		resultError any
	}{
		{
			name:        validator.BooleanName,
			argLanguage: []language.Tag{language.English},
			argError:    validator.NewBoolean(true).ValidateAny(false),
			resultValue: "must a boolean true.",
			resultOk:    true,
		},
		{
			name:        validator.InListName,
			argLanguage: []language.Tag{language.English},
			argError:    validator.NewInList([]string{"A", "B"}).ValidateAny("C"),
			resultValue: "must one of A, B.",
			resultOk:    true,
		},
		{
			name:        validator.LengthName,
			argLanguage: []language.Tag{language.English},
			argError: validator.NewSliceLength[[]string](
				validator.NewMinimum[int](1, true),
			).ValidateAny([]string{}),
			resultValue: []any{
				"string[] length is invalid.",
				"must greater or equal than 1, actual 0.",
			},
			resultOk: true,
		},
		{
			name:        validator.MapName,
			argLanguage: []language.Tag{language.English},
			argError: validator.NewMap[map[string]string](
				validator.NewInList([]string{"A", "B"}),
				validator.NewInList([]string{"A", "B"}),
			).ValidateAny(map[string]string{"1": "2"}),
			resultValue: map[string]interface{}{
				"1": []any{
					[]any{
						"key '1' is invalid.",
						"must one of A, B.",
					},
					[]any{
						"value '2' is invalid.",
						"must one of A, B.",
					},
				},
			},
			resultOk:    true,
			resultError: nil,
		},
		{
			name:        validator.MaximumName,
			argLanguage: []language.Tag{language.English},
			argError:    validator.NewMaximum[int](5, true).ValidateAny(6),
			resultValue: "must lower or equal than 5, actual 6.",
			resultOk:    true,
		},
		{
			name:        validator.MinimumName,
			argLanguage: []language.Tag{language.English},
			argError:    validator.NewMinimum[int](5, true).ValidateAny(4),
			resultValue: "must greater or equal than 5, actual 4.",
			resultOk:    true,
		},
		{
			name:        validator.NotEmptyName,
			argLanguage: []language.Tag{language.English},
			argError:    validator.NewNotEmpty[int]().ValidateAny(0),
			resultValue: "must not empty.",
			resultOk:    true,
		},
		{
			name:        validator.NotInListName,
			argLanguage: []language.Tag{language.English},
			argError:    validator.NewNotInList([]string{"A", "B"}).ValidateAny("B"),
			resultValue: "must not one of A, B.",
			resultOk:    true,
		},
		{
			name:        validator.NotNilName,
			argLanguage: []language.Tag{language.English},
			argError:    validator.NewNotNil[*string]().ValidateAny(nil),
			resultValue: "must not empty.",
			resultOk:    true,
		},
		{
			name:        validator.SliceName,
			argLanguage: []language.Tag{language.English},
			argError: validator.NewSlice[[]string](
				validator.NewInList([]string{"A", "B"}),
			).ValidateAny([]string{"1"}),
			resultValue: map[string]any{
				"0": "must one of A, B.",
			},
			resultOk:    true,
			resultError: nil,
		},
		{
			name:        validator.LowerCaseName,
			argLanguage: []language.Tag{language.English},
			argError:    validator.NewLowerCase(true, true).ValidateAny("A"),
			resultValue: "must contain at least one lowercase letter.",
			resultOk:    true,
		},
		{
			name:        validator.UpperCaseName,
			argLanguage: []language.Tag{language.English},
			argError:    validator.NewUpperCase(true, true).ValidateAny("a"),
			resultValue: "must contain at least one uppercase letter.",
			resultOk:    true,
		},
		{
			name:        validator.NumericName,
			argLanguage: []language.Tag{language.English},
			argError:    validator.NewNumeric(true, true).ValidateAny("a"),
			resultValue: "must contain at least one numbers.",
			resultOk:    true,
		},
		{
			name:        validator.WhiteSpaceName,
			argLanguage: []language.Tag{language.English},
			argError:    validator.NewWhiteSpace(true, true).ValidateAny("a"),
			resultValue: "must contain at least one white space.",
			resultOk:    true,
		},
		{
			name:        validator.TimeBeforeName,
			argLanguage: []language.Tag{language.English},
			argError:    validator.NewTimeBefore(frozenTime, true).ValidateAny(frozenTime.Add(-time.Second)),
			resultValue: "must before or equal 2023-01-01T00:00:00Z, actual 2022-12-31T23:59:59Z.",
			resultOk:    true,
		},
		{
			name:        validator.TimeAfterName,
			argLanguage: []language.Tag{language.English},
			argError:    validator.NewTimeAfter(frozenTime, true).ValidateAny(frozenTime.Add(time.Second)),
			resultValue: "must after or equal 2023-01-01T00:00:00Z, actual 2023-01-01T00:00:01Z.",
			resultOk:    true,
		},
		{
			name:        validator.EqualName,
			argLanguage: []language.Tag{language.English},
			argError:    validator.NewEqual(1).ValidateAny(0),
			resultValue: "must not equal to 1, given 0.",
			resultOk:    true,
		},
		{
			name:        validator.NotEqualName,
			argLanguage: []language.Tag{language.English},
			argError:    validator.NewNotEqual(1).ValidateAny(1),
			resultValue: "must equal to 1, given 1.",
			resultOk:    true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {

			parents := translator.TranslatorsAny{}

			parents = append(parents, function.ReturnOrPanic(All(&parents)))

			parents = append(parents, function.ReturnOrPanic(translator2.NewValueDefault(&parents)))
			parents = append(parents, function.ReturnOrPanic(translator2.NewKeyDefault(&parents)))
			parents = append(parents, function.ReturnOrPanic(translator2.NewValueDefault(&parents)))

			parents = append(parents, translator2.NewMap(&parents))
			parents = append(parents, translator2.NewErrors(&parents))
			parents = append(parents, translator2.NewError[error]())

			result, ok, err := parents.TranslateAny(tc.argError, tc.argLanguage)
			assert.Equal(t, tc.resultError, err)
			assert.Equal(t, tc.resultOk, ok)
			assert.Equal(t, tc.resultValue, result)
		})
	}
}
