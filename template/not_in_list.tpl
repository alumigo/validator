{{- /*gotype: github.com/alumigo/validator.Error*/ -}}
{{define "en" -}}
	must not one of {{join .Validator.List ", "}}
{{- end}}
