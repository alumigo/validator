{{- /*gotype: github.com/alumigo/validator/errors.Validator*/ -}}
{{define "en" -}}
	{{- "must greater " -}}
	{{- if .Validator.Inclusive -}}
		{{"or equal "}}
	{{- end -}}
	{{- "than " -}} '{{ value .Validator.Minimum }}'
	{{- ", actual " -}} '{{ value .Value }}'.
{{- end}}


