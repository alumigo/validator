{{- /*gotype: github.com/alumigo/validator/errors.Validator*/ -}}
{{define "en" -}}
	{{- "must lower " -}}
	{{- if .Validator.Inclusive -}}
		{{"or equal "}}
	{{- end -}}
	{{- "than " -}} '{{ value .Validator.Maximum }}'
	{{- ", actual " -}} '{{ value .Value }}'.
{{- end}}