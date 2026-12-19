{{- /*gotype: github.com/alumigo/validator/errors.Validator*/ -}}
{{define "en" -}}

	{{- if .Validator.Inclusive -}}
		must greater or equal than {{ value .Validator.Minimum }}, actual {{ value .Value }}.
	{{- else -}}
		must greater than {{ value .Validator.Minimum }}, actual {{ value .Value }}.
	{{- end -}}

{{- end}}


