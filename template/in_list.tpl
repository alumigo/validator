{{- /*gotype: github.com/alumigo/validator.ErrorValidator[github.com/alumigo/validator.InList]*/ -}}

{{define "en" -}}
	must one of {{join .Error.Validator.List ", "}}
{{- end}}