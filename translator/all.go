package message

import (
	"time"

	"github.com/alumigo/conversion"
	template2 "github.com/alumigo/template"
	translator2 "github.com/alumigo/translator"
	container2 "github.com/alumigo/translator/container"
	conversion2 "github.com/alumigo/translator/conversion"
	"github.com/alumigo/validator"
	"github.com/alumigo/validator/errors"
	"github.com/alumigo/validator/template"
	"golang.org/x/text/language"
)

func All(m translator2.TranslatorAny) (translator2.TranslatorAny, error) {

	valueCallback, err := conversion2.NewValueEn()
	if err != nil {
		return nil, err
	}

	var typeCallback *conversion2.Type
	typeCallback, err = conversion2.NewTypeEn()
	if err != nil {
		return nil, err
	}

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
	templates[validator.LowerCaseName] = func() (template2.Template, error) {
		return template.NewLowerCase(nil)
	}
	templates[validator.NumericName] = func() (template2.Template, error) {
		return template.NewNumeric(nil)
	}
	templates[validator.SymbolName] = func() (template2.Template, error) {
		return template.NewSymbol(nil)
	}
	templates[validator.UpperCaseName] = func() (template2.Template, error) {
		return template.NewUpperCase(nil)
	}
	templates[validator.WhiteSpaceName] = func() (template2.Template, error) {
		return template.NewWhiteSpace(nil)
	}
	templates[validator.TimeBeforeName] = func() (template2.Template, error) {
		return template.NewTimeBefore(nil, time.RFC3339)
	}
	templates[validator.TimeAfterName] = func() (template2.Template, error) {
		return template.NewTimeAfter(nil, time.RFC3339)
	}
	templates[validator.EqualName] = func() (template2.Template, error) {
		return template.NewEqual(nil, template2.CallbackFromConversion(valueCallback.Convert))
	}
	templates[validator.NotEqualName] = func() (template2.Template, error) {
		return template.NewNotEqual(nil, template2.CallbackFromConversion(valueCallback.Convert))
	}

	translators := make(map[string]conversion.Conversion[[]language.Tag, conversion.Conversion[*errors.Validator, any]], len(templates))

	for name, tmpFn := range templates {

		var tml template2.Template
		tml, err = tmpFn()
		if err != nil {
			return nil, err
		}

		var mapped map[language.Tag]template2.Template
		mapped, err = template2.SplitLanguage(tml, false)
		if err != nil {
			return nil, err
		}

		t := container2.NewMapLanguageWithDefaultLanguage[template2.Template](mapped, language.English, nil)

		conversions := container2.NewMapLanguageWrapConversion[*errors.Validator](t)

		translators[name] = conversions

	}

	return NewValidator(translators, m), nil

}
