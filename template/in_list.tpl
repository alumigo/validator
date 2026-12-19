{{- /*gotype: github.com/alumigo/validator/errors.Validator*/ -}}

{{define "en" -}}
	must one of {{join .Validator.List ", "}}.
{{- end}}