{{- /*gotype: github.com/alumigo/validator/errors.Validator*/ -}}
{{define "en"}}

	{{- if and .Validator.Contain .Validator.Match -}}

		must contain at least one uppercase letter.

	{{- else if .Validator.Contain -}}

		must not contain any uppercase letters.

	{{- else if .Validator.Match -}}

		must consist only of uppercase letters.

	{{- else -}}

		must not consist only of uppercase letters.

	{{- end -}}

{{end}}



