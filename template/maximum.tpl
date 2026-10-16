{{- /*gotype: github.com/alumigo/validator.Error*/ -}}
{{define "en" -}}
	{{- "must lower " -}}
	{{- if .Validator.Inclusive -}}
		{{"or equal "}}
	{{- end -}}
	{{- "than " -}} '{{ value .Validator.Maximum }}'
	{{- ", actual " -}} '{{ value .Value }}'.
{{- end}}