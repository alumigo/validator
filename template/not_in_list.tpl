{{- /*gotype: github.com/alumigo/validator/errors.Validator*/ -}}
{{define "en" -}}
	must not one of {{join .Validator.List ", "}}.
{{- end}}
