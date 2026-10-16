{{- /*gotype: github.com/alumigo/validator.Error*/ -}}
{{define "en" -}}
	{{- "must greater " -}}
	{{- if not .Validator.Exclusive -}}
		{{"or equal "}}
	{{- end -}}
	{{- "than " -}} '{{ value .Validator.Minimum }}'
	{{- ", actual " -}} '{{ value .Value }}'.
{{- end}}


