{{- /*gotype: github.com/alumigo/validator/errors.Validator*/ -}}
{{define "en"}}

	{{- if and .Validator.Contain .Validator.Match -}}

		must contain at least one lowercase letter.

	{{- else if .Validator.Contain -}}

		must not contain any lowercase letters.

	{{- else if .Validator.Match -}}

		must consist only of lowercase letters.

	{{- else -}}

		must not consist only of lowercase letters.

	{{- end -}}

{{end}}



