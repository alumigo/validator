package message

import (
	"testing"

	"github.com/alumigo/errors"
	"github.com/alumigo/errors/message"
	"github.com/alumigo/function"
	"github.com/alumigo/validator"
	"github.com/stretchr/testify/assert"
	"golang.org/x/text/language"
)

func TestValidatorCompatibility(t *testing.T) {

}

func TestHandler(t *testing.T) {

	type Test struct {
		Name string
		Age  int
	}

	tests := []struct {
		name            string
		error           error
		paramLang       language.Tag
		resultError     error
		result          any
		resultSerialize any
	}{
		{
			name:            "boolean",
			error:           validator.NewBoolean(true).ValidateT(false),
			result:          "must a boolean true",
			resultSerialize: "must a boolean true",
		},
		{
			name: "slice length",
			error: validator.NewSliceLength[[]int](validator.NewMinimum[int](5, false)).
				ValidateT([]int{0, 1}),
			result:          "list length is invalid, must greater or equal than 5",
			resultSerialize: "list length is invalid, must greater or equal than 5",
		},
		{
			name: "string length",

			error: validator.NewStringsLength(validator.NewMinimum[int](5, false)).
				ValidateT("AB"),
			result:          "length is invalid, must greater or equal than 5",
			resultSerialize: "length is invalid, must greater or equal than 5",
		},
		{
			name: "constant",

			error:           validator.NewInList[string]([]string{"A", "B", "C"}).ValidateT("D"),
			result:          "must one of A, B, C",
			resultSerialize: "must one of A, B, C",
		},
		{
			name: "slice item",

			error: validator.NewSliceItem[[]string](validator.NewNotEmpty[string]()).ValidateT([]string{
				"A", "", "B", "",
			}),
			result: map[string]any{
				"1": "must not empty",
				"3": "must not empty",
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
			name:            "not empty",
			error:           validator.NewNotEmpty[string]().ValidateT(""),
			result:          `must not empty`,
			resultSerialize: "must not empty",
		},
		{
			name: "maximum",

			error:           validator.NewMinimum[int](20, false).ValidateT(19),
			result:          "must greater or equal than 20",
			resultSerialize: "must greater or equal than 20",
		},
		{
			name:            "minimum",
			error:           validator.NewMaximum[int](100, false).ValidateT(110),
			result:          "must lower or equal than 100",
			resultSerialize: "must lower or equal than 100",
		},
		{
			name: "with key",
			error: errors.Map{
				"name": validator.NewNotEmpty[string]().ValidateT(""),
			},
			result: map[string]any{
				"name": `must not empty`,
			},
			resultSerialize: "must not empty",
		},
		{
			name: "with keys",
			error: errors.Map{
				"name": validator.NewNotEmpty[string]().ValidateT(""),
				"age":  validator.NewMinimum[int](20, false).ValidateT(19),
			},
			result: map[string]any{
				"name": "must not empty",
				"age":  "must greater or equal than 20",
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
			error: errors.Map{
				"name": validator.NewNotEmpty[string]().ValidateT(""),
				"age":  validator.NewMinimum[int](20, false).ValidateT(19),
			},
			result: map[string]any{
				"name": "must not empty",
				"age":  "must greater or equal than 20",
			},
			resultSerialize: map[string]any{
				"age":  []string{"must greater or equal than 20"},
				"name": []string{"must not empty"},
			},
		},
		//{
		//	name: "group map",
		//	onExecuteError: func(err error) {
		//		assert.Fail(t, err.Error())
		//	},
		//	error: validator.NewGroup(func(t Test) error {
		//		return error2.Map{
		//			"name": validator.NewNotEmpty[string]().ValidateT(t.Name),
		//			"age":  validator.NewMinimum[int](5, false).ValidateT(t.Age),
		//		}
		//	}).ValidateT(Test{
		//		Name: "",
		//		Age:  0,
		//	}),
		//	result: key_message.Results{
		//		key_message.NewResult([]string{}, []string{"object is invalid"}),
		//		key_message.Map{
		//			"name": key_message.NewResult([]string{}, []string{"must not empty"}),
		//			"age":  key_message.NewResult([]string{}, []string{"must greater or equal than 5"}),
		//		},
		//	},
		//	resultSerialize: []map[string]any{
		//		{
		//			"key":     "",
		//			"message": []string{"object is invalid"},
		//		},
		//		{
		//			"key":     "age",
		//			"message": []string{"must greater or equal than 5"},
		//		},
		//		{
		//			"key":     "name",
		//			"message": []string{"must not empty"},
		//		},
		//	},
		//},
		{
			name: "validators",
			error: validator.ValidatorsT[string]{
				validator.NewNotEmpty[string](),
				validator.NewStringsLength(validator.NewMinimum[int](5, false)),
			}.ValidateT(""),
			result: []any{
				`must not empty`,
				"length is invalid, must greater or equal than 5",
			},
			resultSerialize: []string{
				`must not empty`,
				"length is invalid, must greater or equal than 5",
			},
		},
		//{
		//	name: "group map multi",
		//	onExecuteError: func(err error) {
		//		assert.Fail(t, err.Error())
		//	},
		//	error: validator.NewGroup(func(t Test) error {
		//		return error2.Map{
		//			"name": validator.ValidatorsT[string]{
		//				validator.NewNotEmpty[string](),
		//				validator.NewStringsLength(validator.NewMinimum[int](5, false)),
		//			}.ValidateT(t.Name),
		//			"age": validator.NewMinimum[int](5, false).ValidateT(t.Age),
		//		}
		//	}).ValidateT(Test{
		//		Name: "",
		//		Age:  0,
		//	}),
		//	result: key_message.Results{
		//		key_message.NewResult([]string{}, []string{
		//			"object is invalid",
		//		}),
		//		key_message.Map{
		//			"age": key_message.NewResult([]string{}, []string{
		//				"must greater or equal than 5",
		//			}),
		//			"name": key_message.Results{
		//				key_message.NewResult([]string{}, []string{`must not empty`}),
		//				key_message.NewResult([]string{}, []string{"length is invalid, must greater or equal than 5"}),
		//			},
		//		},
		//	},
		//	resultSerialize: []map[string]any{
		//		{
		//			"key":     "",
		//			"message": []string{"object is invalid"},
		//		},
		//		{
		//			"key":     "age",
		//			"message": []string{"must greater or equal than 5"},
		//		},
		//		{
		//			"key": "name",
		//			"message": []string{
		//				`must not empty`,
		//				"length is invalid, must greater or equal than 5",
		//			},
		//		},
		//	},
		//},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			//
			//tmpl := template2.New("")
			//
			//templatez := translatable.NewTemplate[any](tmpl)
			//Types, err := translatable.NewTypeTemplateEn()
			//_ = templatez
			//_ = err
			//Values, err := translatable.NewValueTemplateEn(Types.Translate)
			//
			//enTmpl, err := template.NewEn(
			//	tmpl,
			//	Types.Translate,
			//	Values.Translate,
			//	//templatez.Translate,
			//	//nil,
			//)
			//
			//assert.Nil(t, err)
			//
			//tMap := translatable.NewMap[translatable.TranslatableT[translatable2.ValidatorParam]](map[language.Tag]translatable.TranslatableT[translatable2.ValidatorParam]{
			//	language.English: translatable2.NewValidator(enTmpl),
			//}, translatable2.NewValidator(enTmpl), nil)
			//
			//h := message.Handlers{
			//	/*handler.NewToAny(*/ NewValidator(tMap), /*)*/
			//	/*handler.NewToAny(*/ message.NewMap(), /*)*/
			//	/*handler.NewToAny(*/ message.NewErrors(), /*)*/
			//}

			messages := message.Messages{}

			messages = append(messages, function.ReturnOrPanic(NewValidatorDefault(&messages, language.English)))

			res, ok, err := messages.Message(tc.error, tc.paramLang)
			_ = err
			assert.Equal(t, ok, true)
			assert.Equal(t, tc.result, res)
			//assert.Equal(t, tc.resultError, err)

			//serialized, err := res.(container.Serializable).Serialized()
			//assert.Nil(t, err)
			//assert.Equal(t, tc.resultSerialize, serialized)

		})
	}
}
