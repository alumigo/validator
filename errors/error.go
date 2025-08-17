package errors

//type Error interface {
//	error
//	Unwrap() error
//	//Prepend(error) error
//	//PrependKey(string)
//	//Translate(translator i18n.I18n[Code]) []*result.Result
//	//Translate(translator i18n.I18n[Code]) []result.Result
//	//Translate2(translator i18n.I18n[Code]) map[string][]string
//}

type Named interface {
	Name() string
}
