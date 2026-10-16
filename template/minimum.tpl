{{- /*gotype: github.com/alumigo/validator.Error*/ -}}
{{define "en" -}}
	{{- "must greater " -}}
	{{- if .Validator.Inclusive -}}
		{{"or equal "}}
	{{- end -}}
	{{- "than " -}} '{{ value .Validator.Minimum }}'
	{{- ", actual " -}} '{{ value .Value }}'.
{{- end}}


