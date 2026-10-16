{{- /*gotype: github.com/alumigo/validator.Error*/ -}}

{{define "en" -}}
	must one of {{join .Validator.List ", "}}
{{- end}}