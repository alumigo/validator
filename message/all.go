package message

import (
	"github.com/alumigo/errors/translator"
	template2 "github.com/alumigo/template"
	translator2 "github.com/alumigo/translator"
	container2 "github.com/alumigo/translator/container"
	conversion2 "github.com/alumigo/translator/conversion"
	"github.com/alumigo/validator"
	"github.com/alumigo/validator/errors"
	"github.com/alumigo/validator/template"
	"golang.org/x/text/language"
)

func All(m translator2.TranslatorAny) ([]translator2.TranslatorAny, error) {

	valueCallback, err := conversion2.NewValueEn()
	if err != nil {
		return nil, err
	}

	typeCallback, err := conversion2.NewTypeEn()
	if err != nil {
		return nil, err
	}

	messages := translator2.TranslatorsAny{}

	templates := make(map[string]func() (template2.Template, error))
	templates[validator.BooleanName] = func() (template2.Template, error) {
		return template.NewBoolean(nil, template2.CallbackFromConversion(valueCallback.Convert))
	}
	templates[validator.InListName] = func() (template2.Template, error) {
		return template.NewInList(nil)
	}
	templates[validator.NotInListName] = func() (template2.Template, error) {
		return template.NewNotInList(nil)
	}
	templates[validator.LengthName] = func() (template2.Template, error) {
		return template.NewLength(nil, template2.CallbackFromConversion(typeCallback.Convert))
	}
	templates[validator.MinimumName] = func() (template2.Template, error) {
		return template.NewMinimum(nil, template2.CallbackFromConversion(valueCallback.Convert))
	}
	templates[validator.MaximumName] = func() (template2.Template, error) {
		return template.NewMaximum(nil, template2.CallbackFromConversion(valueCallback.Convert))
	}
	templates[validator.NotEmptyName] = func() (template2.Template, error) {
		return template.NewNotEmpty(nil)
	}
	templates[validator.NotNilName] = func() (template2.Template, error) {
		return template.NewNotNil(nil)
	}
	templates[validator.FileHeaderLengthName] = func() (template2.Template, error) {
		return template.NewFileHeaderLength(nil)
	}
	templates[validator.FileHeaderTypeName] = func() (template2.Template, error) {
		return template.NewFileHeaderType(nil)
	}
	templates[validator.EmailName] = func() (template2.Template, error) {
		return template.NewEmail(nil, template2.CallbackFromConversion(valueCallback.Convert))
	}

	{ // templated
		for name, tmpFn := range templates {

			tml, err := tmpFn()
			if err != nil {
				return nil, err
			}

			mapped, err := template2.SplitLanguage(tml, false)
			if err != nil {
				return nil, err
			}

			t := container2.NewMapLanguageWithDefaultLanguage[template2.Template](mapped, language.English, nil)

			conversions := container2.NewMapLanguageWrapConversion[*errors.Validator](t)

			ms := NewValidator(name, conversions, m)
			messages = append(messages, ms)
		}
	}

	{ // value
		msg, err := translator.NewValueDefault(m)
		if err != nil {
			return nil, err
		}
		messages = append(messages, msg)

	}

	{ // key
		msg, err := translator.NewKeyDefault(m)
		if err != nil {
			return nil, err
		}
		messages = append(messages, msg)
	}

	messages = append(messages, translator.NewMap(m))
	messages = append(messages, translator.NewErrors(m))
	messages = append(messages, translator.NewError[error]())

	return messages, nil

}
