package handler

import (
	"github.com/aeralia/errors/handler"
	"github.com/aeralia/i18n/translatable"
	errors2 "github.com/aeralia/validator/errors"
	translatable2 "github.com/aeralia/validator/i18n/translatable"
	"golang.org/x/text/language"
)

type Validator struct {
	translator *translatable.Map[translatable.TranslatableT[translatable2.ValidatorParam]]
	handler.ComposeHandler[*errors2.Validator]
}

func NewValidator(translator *translatable.Map[translatable.TranslatableT[translatable2.ValidatorParam]]) *Validator {

	result := &Validator{
		translator: translator,
	}
	result.ComposeHandler = handler.ComposeHandler[*errors2.Validator]{
		HandlerT: result,
	}

	return result
}

//func (this *Validator) HandleT2(err *errors2.Validator, lang language.Tag, h []handler.Handler) (any, bool) {
//
//	tmpl := template2.New("")
//
//	Types, err1 := translatable.NewTypeTemplateEn()
//	_ = err1
//	Values, err1 := translatable.NewValueTemplateEn(Types.Translate)
//	T, err1 := template.NewEn(
//		tmpl,
//		Types.Translate,
//		Values.Translate,
//		func(a error) (any, error) {
//			res, _ := handler.Handlers(h).Handle(a, lang, h)
//			return res, nil
//		},
//	)
//
//	buffer := &bytes.Buffer{}
//	err1 = T.ExecuteTemplate(buffer, err.Validator.Name(), err)
//
//	return buffer.String(), true
//
//	//translated, e := translator.Translate(err)
//	//if e != nil {
//	//	return handler.HandlersExclude(this, h, e, lang)
//	//	//return handlers.Handlers(h).Handle(e, lang, h)
//	//}
//	//return translated, true
//
//}

func (this *Validator) HandleT(err *errors2.Validator, lang language.Tag, h []handler.Handler) (any, bool) {

	//name := err.Validator.Name()
	// TODO FIX
	translator, ok, e := this.translator.GetItemT(lang)
	_ = e
	_ = ok
	translated, e := translator.TranslateT(translatable2.ValidatorParam{
		Error: err,
		Translate: func(a error) (any, error) {
			res, ok := this.Handle(a, lang, h)
			// TODO HANDLE
			_ = ok
			return res, nil
		},
	})
	if e != nil {
		return handler.HandlersExclude(this, h, e, lang)
		//return handlers.Handlers(h).Handle(e, lang, h)
	}
	return translated, true

}
