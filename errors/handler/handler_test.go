package handler

import (
	"testing"
	template2 "text/template"

	"github.com/aeralia/errors/handler"
	"github.com/aeralia/errors/handlers"
	"github.com/aeralia/errors/key_message"
	"github.com/aeralia/i18n/language_mapped"
	"github.com/aeralia/i18n/translatable"
	error2 "github.com/aeralia/validator/errors"
	"github.com/aeralia/validator/translation"
	"github.com/aeralia/validator/validator"
	"github.com/aeralia/value/container"
	"github.com/stretchr/testify/assert"
	"golang.org/x/text/language"
)

func TestHandler(t *testing.T) {

	type Test struct {
		Name string
		Age  int
	}

	tests := []struct {
		name            string
		onExecuteError  func(err error)
		error           error
		paramLang       language.Tag
		resultError     error
		result          any
		resultSerialize any
	}{
		{
			name: "boolean",
			onExecuteError: func(err error) {
				assert.Fail(t, err.Error())
			},
			error:  validator.NewBoolean(true).Validate(false),
			result: key_message.NewResult(nil, []string{"must a boolean true"}),
			resultSerialize: []map[string]any{
				{
					"key": "",
					"message": []string{
						"must a boolean true",
					},
				},
			},
		},
		{
			name: "slice length",
			onExecuteError: func(err error) {
				assert.Fail(t, err.Error())
			},
			error: validator.NewSlicesLength[int](validator.NewMinimum[int](5, false)).
				Validate([]int{0, 1}),
			result: key_message.NewResult(nil, []string{"list length is invalid, must greater or equal than 5"}),
			resultSerialize: []map[string]any{
				{
					"key": "",
					"message": []string{
						"list length is invalid, must greater or equal than 5",
					},
				},
			},
		},
		{
			name: "string length",
			onExecuteError: func(err error) {
				assert.Fail(t, err.Error())
			},
			error: validator.NewStringsLength(validator.NewMinimum[int](5, false)).
				Validate("AB"),
			result: key_message.NewResult(nil, []string{"length is invalid, must greater or equal than 5"}),
			resultSerialize: []map[string]any{
				{
					"key": "",
					"message": []string{
						"length is invalid, must greater or equal than 5",
					},
				},
			},
		},
		{
			name: "constant",
			onExecuteError: func(err error) {
				assert.Fail(t, err.Error())
			},
			error:  validator.NewInList[string]([]string{"A", "B", "C"}).Validate("D"),
			result: key_message.NewResult(nil, []string{"must one of A, B, C"}),
			resultSerialize: []map[string]any{
				{
					"key": "",
					"message": []string{
						"must one of A, B, C",
					},
				},
			},
		},
		{
			name: "slice item",
			onExecuteError: func(err error) {
				assert.Fail(t, err.Error())
			},
			error: validator.NewSliceItem(validator.NewNotEmpty[string]()).Validate([]string{
				"A", "", "B", "",
			}),
			result: key_message.Results{
				key_message.NewResult(nil, []string{`list item is invalid`}),
				key_message.Map{
					"1": key_message.NewResult([]string{}, []string{`must not empty`}),
					"3": key_message.NewResult([]string{}, []string{`must not empty`}),
				},
			},
			resultSerialize: []map[string]any{
				{
					"key":     "",
					"message": []string{"list item is invalid"},
				},
				{
					"key":     "1",
					"message": []string{"must not empty"},
				},
				{
					"key":     "3",
					"message": []string{"must not empty"},
				},
			},
		},
		{
			name: "not empty",
			onExecuteError: func(err error) {
				assert.Fail(t, err.Error())
			},
			error:  validator.NewNotEmpty[string]().Validate(""),
			result: key_message.NewResult([]string{}, []string{`must not empty`}),
			resultSerialize: []map[string]any{
				{
					"key":     "",
					"message": []string{"must not empty"},
				},
			},
		},
		{
			name: "maximum",
			onExecuteError: func(err error) {
				assert.Fail(t, err.Error())
			},
			error:  validator.NewMinimum[int](20, false).Validate(19),
			result: key_message.NewResult([]string{}, []string{"must greater or equal than 20"}),
			resultSerialize: []map[string]any{
				{
					"key":     "",
					"message": []string{"must greater or equal than 20"},
				},
			},
		},
		{
			name: "minimum",
			onExecuteError: func(err error) {
				assert.Fail(t, err.Error())
			},
			error:  validator.NewMaximum[int](100, false).Validate(110),
			result: key_message.NewResult([]string{}, []string{"must lower or equal than 100"}),
			resultSerialize: []map[string]any{
				{
					"key":     "",
					"message": []string{"must lower or equal than 100"},
				},
			},
		},
		{
			name: "with key",
			onExecuteError: func(err error) {
				assert.Fail(t, err.Error())
			},
			error: error2.Map{
				"name": validator.NewNotEmpty[string]().Validate(""),
			},
			result: key_message.Map{
				"name": key_message.NewResult([]string{}, []string{`must not empty`}),
			},
			resultSerialize: []map[string]any{
				{
					"key":     "name",
					"message": []string{"must not empty"},
				},
			},
		},
		{
			name: "with keys",
			onExecuteError: func(err error) {
				assert.Fail(t, err.Error())
			},
			error: error2.Map{
				"name": validator.NewNotEmpty[string]().Validate(""),
				"age":  validator.NewMinimum[int](20, false).Validate(19),
			},
			result: key_message.Map{
				"name": key_message.NewResult([]string{}, []string{"must not empty"}),
				"age":  key_message.NewResult([]string{}, []string{"must greater or equal than 20"}),
			},
			resultSerialize: []map[string]any{
				{
					"key":     "age",
					"message": []string{"must greater or equal than 20"},
				},
				{
					"key":     "name",
					"message": []string{"must not empty"},
				},
			},
		},
		{
			name: "with keys",
			onExecuteError: func(err error) {
				assert.Fail(t, err.Error())
			},
			error: error2.Map{
				"name": validator.NewNotEmpty[string]().Validate(""),
				"age":  validator.NewMinimum[int](20, false).Validate(19),
			},
			result: key_message.Map{
				"name": key_message.NewResult([]string{}, []string{"must not empty"}),
				"age":  key_message.NewResult([]string{}, []string{"must greater or equal than 20"}),
			},
			resultSerialize: []map[string]any{
				{
					"key":     "age",
					"message": []string{"must greater or equal than 20"},
				},
				{
					"key":     "name",
					"message": []string{"must not empty"},
				},
			},
		},
		{
			name: "group map",
			onExecuteError: func(err error) {
				assert.Fail(t, err.Error())
			},
			error: validator.NewGroup(func(t Test) error {
				return error2.Map{
					"name": validator.NewNotEmpty[string]().Validate(t.Name),
					"age":  validator.NewMinimum[int](5, false).Validate(t.Age),
				}
			}).Validate(Test{
				Name: "",
				Age:  0,
			}),
			result: key_message.Results{
				key_message.NewResult([]string{}, []string{"object is invalid"}),
				key_message.Map{
					"name": key_message.NewResult([]string{}, []string{"must not empty"}),
					"age":  key_message.NewResult([]string{}, []string{"must greater or equal than 5"}),
				},
			},
			resultSerialize: []map[string]any{
				{
					"key":     "",
					"message": []string{"object is invalid"},
				},
				{
					"key":     "age",
					"message": []string{"must greater or equal than 5"},
				},
				{
					"key":     "name",
					"message": []string{"must not empty"},
				},
			},
		},
		{
			name: "validators",
			onExecuteError: func(err error) {
				assert.Fail(t, err.Error())
			},
			error: validator.Validators[string]{
				validator.NewNotEmpty[string](),
				validator.NewStringsLength(validator.NewMinimum[int](5, false)),
			}.Validate(""),
			result: key_message.Results{
				key_message.NewResult([]string{}, []string{`must not empty`}),
				key_message.NewResult([]string{}, []string{"length is invalid, must greater or equal than 5"}),
			},
			resultSerialize: []map[string]any{
				{
					"key": "",
					"message": []string{
						`must not empty`,
						"length is invalid, must greater or equal than 5",
					},
				},
			},
		},
		{
			name: "group map multi",
			onExecuteError: func(err error) {
				assert.Fail(t, err.Error())
			},
			error: validator.NewGroup(func(t Test) error {
				return error2.Map{
					"name": validator.Validators[string]{
						validator.NewNotEmpty[string](),
						validator.NewStringsLength(validator.NewMinimum[int](5, false)),
					}.Validate(t.Name),
					"age": validator.NewMinimum[int](5, false).Validate(t.Age),
				}
			}).Validate(Test{
				Name: "",
				Age:  0,
			}),
			result: key_message.Results{
				key_message.NewResult([]string{}, []string{
					"object is invalid",
				}),
				key_message.Map{
					"age": key_message.NewResult([]string{}, []string{
						"must greater or equal than 5",
					}),
					"name": key_message.Results{
						key_message.NewResult([]string{}, []string{`must not empty`}),
						key_message.NewResult([]string{}, []string{"length is invalid, must greater or equal than 5"}),
					},
				},
			},
			resultSerialize: []map[string]any{
				{
					"key":     "",
					"message": []string{"object is invalid"},
				},
				{
					"key":     "age",
					"message": []string{"must greater or equal than 5"},
				},
				{
					"key": "name",
					"message": []string{
						`must not empty`,
						"length is invalid, must greater or equal than 5",
					},
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {

			tmpl := template2.New("")

			templatez := translatable.NewTemplate(tmpl)
			Types := translatable.NewTypeEn().TranslateValue

			var err error
			_, err = translation.NewEn(
				tmpl,
				Types,
				translatable.NewValueEn(Types).TranslateValue,
				templatez.Translate,
			)
			assert.Nil(t, err)

			tMap := language_mapped.NewLanguageMapped[translatable.Translatable](map[language.Tag]translatable.Translatable{
				language.English: templatez,
			}, templatez)

			h := handlers.Handlers{
				handler.NewToAny(NewValidator(tMap)),
				handler.NewToAny(NewValidatorMap(tMap)),
				handler.NewToAny(NewValidators(tMap)),
			}

			res, err := h.Handle(tc.error, tc.paramLang, nil)
			assert.Equal(t, tc.result, res)
			assert.Equal(t, tc.resultError, err)

			serialized, err := res.(container.Serializable).Serialized()
			assert.Nil(t, err)
			assert.Equal(t, tc.resultSerialize, serialized)

		})
	}
}
