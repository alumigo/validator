package message

import (
	"github.com/alumigo/errors/message"
	container2 "github.com/alumigo/i18n/container"
	conversion2 "github.com/alumigo/i18n/conversion"
	template2 "github.com/alumigo/strings/template"
	"github.com/alumigo/validator"
	"github.com/alumigo/validator/template"
	"golang.org/x/text/language"
)

func All(m message.Message) ([]message.Message, error) {

	valueCallback, err := conversion2.NewValueEn()
	if err != nil {
		return nil, err
	}

	typeCallback, err := conversion2.NewTypeEn()
	if err != nil {
		return nil, err
	}

	messages := message.Messages{}

	templates := make(map[string]func() (template2.Template, error))
	templates[validator.BooleanName] = func() (template2.Template, error) {
		return template.NewBoolean(nil, valueCallback.ConvertParamT)
	}
	templates[validator.InListName] = func() (template2.Template, error) {
		return template.NewInList(nil)
	}
	templates[validator.NotInListName] = func() (template2.Template, error) {
		return template.NewNotInList(nil)
	}
	templates[validator.LengthName] = func() (template2.Template, error) {
		return template.NewLength(nil, typeCallback.ConvertParamT)
	}
	templates[validator.MinimumName] = func() (template2.Template, error) {
		return template.NewMinimum(nil, valueCallback.ConvertParamT)
	}
	templates[validator.MaximumName] = func() (template2.Template, error) {
		return template.NewMaximum(nil, valueCallback.ConvertParamT)
	}
	templates[validator.NotEmptyName] = func() (template2.Template, error) {
		return template.NewNotEmpty(nil)
	}
	templates[validator.NotNilName] = func() (template2.Template, error) {
		return template.NewNotNil(nil)
	}

	{ // templated
		for name, tmpFn := range templates {

			tml, err := tmpFn()
			if err != nil {
				return nil, err
			}

			mapped, err := container2.NewMapLanguageFromTemplateKey[validator.Error](tml, language.English, false, nil)
			if err != nil {
				return nil, err
			}
			ms := NewValidator(name, mapped, m)
			messages = append(messages, ms)
		}
	}

	{ // value
		msg, err := message.NewValueDefault(m)
		if err != nil {
			return nil, err
		}
		messages = append(messages, msg)

	}

	{ // key
		msg, err := message.NewKeyDefault(m)
		if err != nil {
			return nil, err
		}
		messages = append(messages, msg)
	}

	messages = append(messages, message.NewMap(m))
	messages = append(messages, message.NewErrors(m))
	messages = append(messages, message.NewError[error]())

	return messages, nil

}
