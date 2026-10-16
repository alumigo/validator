{{- /*gotype: github.com/alumigo/validator.Error*/ -}}
{{define "en" -}}
	{{- "must lower " -}}
	{{- if not .Validator.Exclusive -}}
		{{"or equal "}}
	{{- end -}}
	{{- "than " -}} '{{ value .Validator.Maximum }}'
	{{- ", actual " -}} '{{ value .Value }}'.
{{- end}}