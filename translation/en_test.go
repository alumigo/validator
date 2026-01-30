package translation

//
//import (
//	"embed"
//	"github.com/aeralia/errors/errors"
//	"github.com/aeralia/errors/key_message"
//	string2 "github.com/aeralia/reflection/string"
//	"github.com/aeralia/validator/validator"
//	"github.com/stretchr/testify/assert"
//	"fmt"
//	"sort"
//	"strings"
//	"testing"
//)
//
////go:embed tpl/en.tpl
//var typeEn embed.FS
//
//// TestNewEn tests the behavior of the NewEn template's Translate method with various validation error scenarios.
//func TestNewEn(t *testing.T) {
//
//	type Test struct {
//		Name string
//		Age  int
//	}
//
//	tests := []struct {
//		name           string
//		onExecuteError func(err error)
//		error          error
//		results        []*key_message.Single
//	}{
//		{
//			name: "boolean",
//			onExecuteError: func(err error) {
//				assert.Fail(t, err.Error())
//			},
//			error: validator.NewBoolean(true).ValidateT(false),
//			results: []*key_message.Single{
//				key_message.NewResult(nil, []string{"must a boolean false"}),
//			},
//		},
//		{
//			name: "slice length",
//			onExecuteError: func(err error) {
//				assert.Fail(t, err.Error())
//			},
//			error: validator.NewSliceLength[int](validator.NewMinimum[int](5, false)).
//				ValidateT([]int{0, 1}),
//			results: []*key_message.Single{
//				key_message.NewResult(nil, []string{"list length is invalid, must greater or equal than 5"}),
//				//{
//				//	Keys:   []string{},
//				//	Messages: []string{"must greater or equal than 5"},
//				//},
//			},
//		},
//		{
//			name: "string length",
//			onExecuteError: func(err error) {
//				assert.Fail(t, err.Error())
//			},
//			error: validator.NewStringsLength(validator.NewMinimum[int](5, false)).
//				ValidateT("AB"),
//			results: []*key_message.Single{
//				key_message.NewResult(nil, []string{"length is invalid, must greater or equal than 5"}),
//
//				//{
//				//	Keys:   []string{},
//				//	Errors: []string{"length is invalid, must greater or equal than 5"},
//				//},
//				//{
//				//	Keys:   []string{},
//				//	Messages: []string{"must greater or equal than 5"},
//				//},
//			},
//		},
//		{
//			name: "constant",
//			onExecuteError: func(err error) {
//				assert.Fail(t, err.Error())
//			},
//			error: validator.NewInList[string]([]string{"A", "B", "C"}).ValidateT("D"),
//			results: []*key_message.Single{
//				key_message.NewResult(nil, []string{"must one of A, B, C"}),
//
//				//{
//				//	Keys:   []string{},
//				//	Errors: []string{"must one of A, B, C"},
//				//},
//			},
//		},
//		{
//			name: "slice item",
//			onExecuteError: func(err error) {
//				assert.Fail(t, err.Error())
//			},
//			error: validator.NewSliceItem[string](validator.NewNotEmpty[string]()).ValidateT([]string{
//				"A",
//				"",
//				"B",
//				"",
//			}),
//			results: []*key_message.Single{
//				key_message.NewResult(nil, []string{`list item is invalid`}),
//				key_message.NewResult(nil, []string{`must not empty`}),
//				key_message.NewResult(nil, []string{`must not empty`}),
//
//				//{
//				//	Keys:   []string{},
//				//	Errors: []string{`list item is invalid`},
//				//},
//				//{
//				//	Keys:   []string{"1"},
//				//	Errors: []string{`must not empty`},
//				//},
//				//{
//				//	Keys:   []string{"3"},
//				//	Errors: []string{`must not empty`},
//				//},
//			},
//		},
//		{
//			name: "not empty",
//			onExecuteError: func(err error) {
//				assert.Fail(t, err.Error())
//			},
//			error: validator.NewNotEmpty[string]().ValidateT(""),
//			results: []*key_message.Single{
//				key_message.NewResult(nil, []string{`must not empty`}),
//
//				//{
//				//	Keys:   []string{},
//				//	Errors: []string{`must not empty`},
//				//},
//			},
//		},
//		{
//			name: "maximum",
//			onExecuteError: func(err error) {
//				assert.Fail(t, err.Error())
//			},
//			error: validator.NewMinimum[int](20, false).ValidateT(19),
//			results: []*key_message.Single{
//				key_message.NewResult(nil, []string{"must greater or equal than 20"}),
//
//				//{
//				//	Keys:   []string{},
//				//	Errors: []string{"must greater or equal than 20"},
//				//},
//			},
//		},
//		{
//			name: "minimum",
//			onExecuteError: func(err error) {
//				assert.Fail(t, err.Error())
//			},
//			error: validator.NewMaximum[int](100, false).ValidateT(110),
//			results: []*key_message.Single{
//				key_message.NewResult(nil, []string{"must lower or equal than 100"}),
//
//				//{
//				//	Keys:   []string{},
//				//	Errors: []string{"must lower or equal than 100"},
//				//},
//			},
//		},
//		{
//			name: "with key",
//			onExecuteError: func(err error) {
//				assert.Fail(t, err.Error())
//			},
//			error: errors.Map(map[string]error{
//				"name": validator.NewNotEmpty[string]().ValidateT(""),
//			}),
//			results: []*key_message.Single{
//				key_message.NewResult([]string{"name"}, []string{`must not empty`}),
//
//				//{
//				//	Keys:   []string{"name"},
//				//	Errors: []string{`must not empty`},
//				//},
//			},
//		},
//		//{
//		//	name: "with keys",
//		//	onExecuteError: func(err error) {
//		//		assert.Fail(t, err.Error())
//		//	},
//		//	error: validator_error.GetValidators{
//		//		validator.NewKey("name", validator.NewNotEmpty[string]()).ValidateT(""),
//		//		validator.NewKey("age", validator.NewMinimum[int](20, false)).ValidateT(19),
//		//	},
//		//	results: []*key_message.Single{
//		//		key_message.NewResult([]string{"name"}, []string{`must not empty`}),
//		//		key_message.NewResult([]string{"age"}, []string{"must greater or equal than 20"}),
//		//
//		//		//{
//		//		//	Keys:   []string{"name"},
//		//		//	Errors: []string{`must not empty`},
//		//		//},
//		//		//{
//		//		//	Keys:   []string{"age"},
//		//		//	Errors: []string{"must greater or equal than 20"},
//		//		//},
//		//	},
//		//},
//		{
//			name: "with keys",
//			onExecuteError: func(err error) {
//				assert.Fail(t, err.Error())
//			},
//			error: errors.Map(map[string]error{
//				"name": validator.NewNotEmpty[string]().ValidateT(""),
//				"age":  validator.NewMinimum[int](20, false).ValidateT(19),
//			}),
//			results: []*key_message.Single{
//				key_message.NewResult([]string{"name"}, []string{`must not empty`}),
//				key_message.NewResult([]string{"age"}, []string{"must greater or equal than 20"}),
//
//				//{
//				//	Keys:   []string{"name"},
//				//	Errors: []string{`must not empty`},
//				//},
//				//{
//				//	Keys:   []string{"age"},
//				//	Errors: []string{"must greater or equal than 20"},
//				//},
//			},
//		},
//		//{
//		//	name: "group map",
//		//	onExecuteError: func(err error) {
//		//		assert.Fail(t, err.Error())
//		//	},
//		//	error: validator.NewGroup(func(t Test) error {
//		//		return validator_error.Mapped(map[string]error{
//		//			"name": validator.NewNotEmpty[string]().ValidateT(t.Name),
//		//			"age":  validator.NewMinimum[int](5, false).ValidateT(t.Age),
//		//		})
//		//	}).ValidateT(Test{
//		//		Name: "",
//		//		Age:  0,
//		//	}),
//		//	results: []*key_message.Single{
//		//		key_message.NewResult(nil, []string{"object is invalid"}),
//		//		key_message.NewResult(nil, []string{`must not empty`}),
//		//		key_message.NewResult(nil, []string{"must greater or equal than 5"}),
//		//
//		//		//{
//		//		//	Keys:   []string{},
//		//		//	Errors: []string{"object is invalid"},
//		//		//},
//		//		//{
//		//		//	Keys:   []string{"name"},
//		//		//	Errors: []string{`must not empty`},
//		//		//},
//		//		//{
//		//		//	Keys:   []string{"age"},
//		//		//	Errors: []string{"must greater or equal than 5"},
//		//		//},
//		//	},
//		//},
//		//{
//		//	name: "group map multi",
//		//	onExecuteError: func(err error) {
//		//		assert.Fail(t, err.Error())
//		//	},
//		//	error: validator.NewGroup(func(t Test) error {
//		//		return validator_error.Mapped(map[string]error{
//		//			"name": validator.GetValidators[string]{
//		//				validator.NewNotEmpty[string](),
//		//				validator.NewStringsLength(validator.NewMinimum[int](5, false)),
//		//			}.ValidateT(t.Name),
//		//			"age": validator.NewMinimum[int](5, false).ValidateT(t.Age),
//		//		})
//		//	}).ValidateT(Test{
//		//		Name: "",
//		//		Age:  0,
//		//	}),
//		//	results: []*key_message.Single{
//		//		key_message.NewResult(nil,
//		//			[]string{"object is invalid"},
//		//		),
//		//		key_message.NewResult([]string{"name"}, []string{
//		//			`must not empty`,
//		//			"length is invalid, must greater or equal than 5",
//		//		}),
//		//		key_message.NewResult([]string{"age"},
//		//			[]string{"must greater or equal than 5"},
//		//		),
//		//
//		//		//{
//		//		//	Keys:   []string{},
//		//		//	Errors: []string{"object is invalid"},
//		//		//},
//		//		//{
//		//		//	Keys: []string{"name"},
//		//		//	Errors: []string{
//		//		//		`must not empty`,
//		//		//		"length is invalid, must greater or equal than 5",
//		//		//	},
//		//		//},
//		//		//{
//		//		//	Keys:   []string{"age"},
//		//		//	Errors: []string{"must greater or equal than 5"},
//		//		//},
//		//	},
//		//},
//	}
//
//	for _, tc := range tests {
//		t.Run(tc.name, func(t *testing.T) {
//
//			template, err := NewEn(tc.onExecuteError, string2.EnType(), func(a any) (string, error) {
//				return fmt.Sprintf("%v", a)
//			}, func(s string, a any) (string, error) {
//				return "", nil
//			})
//			results := tc.error.(validator_error.Error).Translate(template)
//
//			results is unordered, reorder results for easier to test
//			sort.SliceStable(tc.results, func(i, j int) bool {
//				return strings.Join(tc.results[i].Keys, "") < strings.Join(tc.results[j].Keys, "")
//			})
//			sort.SliceStable(results, func(i, j int) bool {
//				return strings.Join(results[i].Keys, "") < strings.Join(results[j].Keys, "")
//			})
//
//			assert.Equal(t, tc.results, results)
//
//		})
//	}
//}

//func TestNewEnTpl(t *testing.T) {
//
//	type Test struct {
//		Name string
//		Age  int
//	}
//
//	tests := []struct {
//		name           string
//		onExecuteError func(err error)
//		error          error
//		results        []*key_message.Single
//	}{
//		{
//			name: "boolean",
//			onExecuteError: func(err error) {
//				assert.Fail(t, err.Error())
//			},
//			error: validator.NewBoolean(true).ValidateT(false),
//			results: []*key_message.Single{
//				{
//					Keys:   []string{},
//					Errors: []string{"must a boolean false"},
//				},
//			},
//		},
//		{
//			name: "slice length",
//			onExecuteError: func(err error) {
//				assert.Fail(t, err.Error())
//			},
//			error: validator.NewSlicesLength[int](validator.NewMinimum[int](5, false)).
//				ValidateT([]int{0, 1}),
//			results: []*key_message.Single{
//				{
//					Keys:   []string{},
//					Errors: []string{"list length is invalid, must greater or equal than 5"},
//				},
//				//{
//				//	Keys:   []string{},
//				//	Messages: []string{"must greater or equal than 5"},
//				//},
//			},
//		},
//		{
//			name: "string length",
//			onExecuteError: func(err error) {
//				assert.Fail(t, err.Error())
//			},
//			error: validator.NewStringsLength(validator.NewMinimum[int](5, false)).
//				ValidateT("AB"),
//			results: []*key_message.Single{
//				{
//					Keys:   []string{},
//					Errors: []string{"length is invalid, must greater or equal than 5"},
//				},
//				//{
//				//	Keys:   []string{},
//				//	Messages: []string{"must greater or equal than 5"},
//				//},
//			},
//		},
//		{
//			name: "constant",
//			onExecuteError: func(err error) {
//				assert.Fail(t, err.Error())
//			},
//			error: validator.NewInList[string]([]string{"A", "B", "C"}).ValidateT("D"),
//			results: []*key_message.Single{
//				{
//					Keys:   []string{},
//					Errors: []string{"must one of A, B, C"},
//				},
//			},
//		},
//		{
//			name: "slice item",
//			onExecuteError: func(err error) {
//				assert.Fail(t, err.Error())
//			},
//			error: validator.NewSliceItem(validator.NewNotEmpty[string]()).ValidateT([]string{
//				"A",
//				"",
//				"B",
//				"",
//			}),
//			results: []*key_message.Single{
//				{
//					Keys:   []string{},
//					Errors: []string{`list item is invalid`},
//				},
//				{
//					Keys:   []string{"1"},
//					Errors: []string{`must not empty`},
//				},
//				{
//					Keys:   []string{"3"},
//					Errors: []string{`must not empty`},
//				},
//			},
//		},
//		{
//			name: "not empty",
//			onExecuteError: func(err error) {
//				assert.Fail(t, err.Error())
//			},
//			error: validator.NewNotEmpty[string]().ValidateT(""),
//			results: []*key_message.Single{
//				{
//					Keys:   []string{},
//					Errors: []string{`must not empty`},
//				},
//			},
//		},
//		{
//			name: "maximum",
//			onExecuteError: func(err error) {
//				assert.Fail(t, err.Error())
//			},
//			error: validator.NewMinimum[int](20, false).ValidateT(19),
//			results: []*key_message.Single{
//				{
//					Keys:   []string{},
//					Errors: []string{"must greater or equal than 20"},
//				},
//			},
//		},
//		{
//			name: "minimum",
//			onExecuteError: func(err error) {
//				assert.Fail(t, err.Error())
//			},
//			error: validator.NewMaximum[int](100, false).ValidateT(110),
//			results: []*key_message.Single{
//				{
//					Keys:   []string{},
//					Errors: []string{"must lower or equal than 100"},
//				},
//			},
//		},
//		{
//			name: "with key",
//			onExecuteError: func(err error) {
//				assert.Fail(t, err.Error())
//			},
//			error: validator_error.Mapped(map[string]error{
//				"name": validator.NewNotEmpty[string]().ValidateT(""),
//			}),
//			results: []*key_message.Single{
//				{
//					Keys:   []string{"name"},
//					Errors: []string{`must not empty`},
//				},
//			},
//		},
//		{
//			name: "with keys",
//			onExecuteError: func(err error) {
//				assert.Fail(t, err.Error())
//			},
//			error: validator_error.GetValidators{
//				validator.NewKey("name", validator.NewNotEmpty[string]()).ValidateT(""),
//				validator.NewKey("age", validator.NewMinimum[int](20, false)).ValidateT(19),
//			},
//			results: []*key_message.Single{
//				{
//					Keys:   []string{"name"},
//					Errors: []string{`must not empty`},
//				},
//				{
//					Keys:   []string{"age"},
//					Errors: []string{"must greater or equal than 20"},
//				},
//			},
//		},
//		{
//			name: "with keys",
//			onExecuteError: func(err error) {
//				assert.Fail(t, err.Error())
//			},
//			error: validator_error.Mapped(map[string]error{
//				"name": validator.NewNotEmpty[string]().ValidateT(""),
//				"age":  validator.NewMinimum[int](20, false).ValidateT(19),
//			}),
//			results: []*key_message.Single{
//				{
//					Keys:   []string{"name"},
//					Errors: []string{`must not empty`},
//				},
//				{
//					Keys:   []string{"age"},
//					Errors: []string{"must greater or equal than 20"},
//				},
//			},
//		},
//		{
//			name: "group map",
//			onExecuteError: func(err error) {
//				assert.Fail(t, err.Error())
//			},
//			error: validator.NewGroup(func(t Test) error {
//				return validator_error.Mapped(map[string]error{
//					"name": validator.NewNotEmpty[string]().ValidateT(t.Name),
//					"age":  validator.NewMinimum[int](5, false).ValidateT(t.Age),
//				})
//			}).ValidateT(Test{
//				Name: "",
//				Age:  0,
//			}),
//			results: []*key_message.Single{
//				{
//					Keys:   []string{},
//					Errors: []string{"object is invalid"},
//				},
//				{
//					Keys:   []string{"name"},
//					Errors: []string{`must not empty`},
//				},
//				{
//					Keys:   []string{"age"},
//					Errors: []string{"must greater or equal than 5"},
//				},
//			},
//		},
//		{
//			name: "group map multi",
//			onExecuteError: func(err error) {
//				assert.Fail(t, err.Error())
//			},
//			error: validator.NewGroup(func(t Test) error {
//				return validator_error.Mapped(map[string]error{
//					"name": validator.GetValidators[string]{
//						validator.NewNotEmpty[string](),
//						validator.NewStringsLength(validator.NewMinimum[int](5, false)),
//					}.ValidateT(t.Name),
//					"age": validator.NewMinimum[int](5, false).ValidateT(t.Age),
//				})
//			}).ValidateT(Test{
//				Name: "",
//				Age:  0,
//			}),
//			results: []*key_message.Single{
//				{
//					Keys:   []string{},
//					Errors: []string{"object is invalid"},
//				},
//				{
//					Keys: []string{"name"},
//					Errors: []string{
//						`must not empty`,
//						"length is invalid, must greater or equal than 5",
//					},
//				},
//				{
//					Keys:   []string{"age"},
//					Errors: []string{"must greater or equal than 5"},
//				},
//			},
//		},
//	}
//
//	for _, tc := range tests {
//		t.Run(tc.name, func(t *testing.T) {
//
//			tmpl, err := template2.ParseFS(typeEn)
//			assert.Nil(t, err)
//
//			template := translatable.NewTemplate(tmpl, func(err error) {
//				panic(err)
//			})
//
//			handler.NewType(func(e *validator_error.Validator, i []handler2.HandlerT[map[string][]string]) (map[string][]string, bool) {
//
//				message := template.Translate(e.Validator.Name(), e)
//
//				result := map[string][]string{}
//				result["key"] = append(result["key"], e.Keys...)
//				result["error"] = append(result["error"], message)
//
//				if e.Previous != nil {
//
//					translated, ok := handlers.Handlers[any](i).HandleT(e, i)
//					if ok {
//
//						switch asert := translated.(type) {
//						case map[string][]string:
//							for k, v := range asert {
//								result[k] = append(result[k], v...)
//							}
//
//						case map[string]string:
//							for k, v := range asert {
//								result[k] = append(result[k], v)
//							}
//						case string:
//							result["error"] = append(result["error"], asert)
//						case any:
//							result["error"] = append(result["error"], fmt.Sprint(asert))
//						}
//
//					} else {
//
//						result["error"] = append(result["error"], e.Previous.Error())
//					}
//
//				}
//
//				return result
//
//			})
//
//			//tmpl, err := template2.ParseFS(typeEn)
//			//assert.Nil(t, err)
//			//
//			//template := i18n2.NewTemplate(tmpl, func(err error) {
//			//	panic(err)
//			//})
//			//
//			//template.Translate()
//			//results := tc.error.(validator_error.Error).Translate(template)
//			//
//			//// results is unordered, reorder results for easier to test
//			//sort.SliceStable(tc.results, func(i, j int) bool {
//			//	return strings.Join(tc.results[i].Keys, "") < strings.Join(tc.results[j].Keys, "")
//			//})
//			//sort.SliceStable(results, func(i, j int) bool {
//			//	return strings.Join(results[i].Keys, "") < strings.Join(results[j].Keys, "")
//			//})
//			//
//			//assert.Equal(t, tc.results, results)
//
//		})
//	}
//}
