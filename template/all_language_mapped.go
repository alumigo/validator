package template

//
//import (
//	conversion2 "github.com/alumigo/conversion"
//	"github.com/alumigo/errors"
//	"github.com/alumigo/i18n/container"
//	"github.com/alumigo/i18n/conversion"
//	template2 "github.com/alumigo/strings/template"
//	"github.com/alumigo/validator"
//	"github.com/samber/lo"
//	"golang.org/x/text/language"
//)
//
//func AllLanguageMapped(
//	defaultLanguage language.Tag,
//	// Type func(any) (string, error),
//	// value func(any) (string, error),
//) (*container.MapLanguageTemplate[conversion2.Parameter[lo.Entry[string, *validator.ErrorValidator]]], error) {
//
//	pairs := map[language.Tag]func() (template2.Template, error){
//		language.English: func() (template2.Template, error) {
//
//			T, err := conversion.NewTypeEn()
//			if err != nil {
//				return nil, err
//			}
//			V, err := conversion.NewValueEn()
//			if err != nil {
//				return nil, err
//			}
//
//			return NewEn(nil, T.ConvertParamT, V.ConvertParamT)
//		},
//		language.Japanese: func() (template2.Template, error) {
//
//			T, err := conversion.NewTypeEn()
//			if err != nil {
//				return nil, err
//			}
//			V, err := conversion.NewValueEn()
//			if err != nil {
//				return nil, err
//			}
//
//			return NewJa(nil, T.ConvertParamT, V.ConvertParamT)
//		},
//		language.Korean: func() (template2.Template, error) {
//
//			T, err := conversion.NewTypeEn()
//			if err != nil {
//				return nil, err
//			}
//			V, err := conversion.NewValueEn()
//			if err != nil {
//				return nil, err
//			}
//
//			return NewZh(nil, T.ConvertParamT, V.ConvertParamT)
//		},
//	}
//
//	lang := container.NewMapLanguage[conversion2.Parameter[lo.Entry[string, *validator.ErrorValidator]]](nil, nil)
//
//	for key, val := range pairs {
//
//		tmpl, err := val()
//		if err != nil {
//			return nil, err
//		}
//
//		result2, err := conversion.NewTemplateBlock[*validator.ErrorValidator](tmpl, func(template template2.Template) (conversion.Conversion[*validator.ErrorValidator], error) {
//			return conversion.NewTemplate[*validator.ErrorValidator](template), nil
//		})
//		if err != nil {
//			return nil, err
//		}
//		err = lang.SetItemT(key, result2)
//		if err != nil {
//			return nil, err
//		}
//	}
//
//	if defaultLanguage != language.Und {
//
//		def, ok, err := lang.GetItemT(defaultLanguage)
//		if err != nil {
//			return nil, err
//		}
//		if !ok {
//			return nil, errors.NewKey(defaultLanguage, errors.NewNotFound())
//		}
//
//		_ = lang.Default().Set(def)
//	}
//
//	return lang, nil
//
//}
