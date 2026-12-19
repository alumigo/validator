{{- /*gotype: github.com/alumigo/validator/errors.Validator*/ -}}
{{define "en"}}

	{{- if and .Validator.Contain .Validator.Match -}}

		must contain at least one numbers.

	{{- else if .Validator.Contain -}}

		must not contain any numbers.

	{{- else if .Validator.Match -}}

		must consist only of numbers.

	{{- else -}}

		must not consist only of numbers.

	{{- end -}}

{{end}}



