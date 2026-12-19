{{- /*gotype: github.com/alumigo/validator/errors.Validator*/ -}}
{{define "en"}}

	{{- if and .Validator.Contain .Validator.Match -}}

		must contain at least one white space.

	{{- else if .Validator.Contain -}}

		must not contain any white space.

	{{- else if .Validator.Match -}}

		must consist only of white space.

	{{- else -}}

		must not consist only of white space.

	{{- end -}}

{{end}}



