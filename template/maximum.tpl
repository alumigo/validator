{{- /*gotype: github.com/alumigo/validator/errors.Validator*/ -}}
{{define "en" -}}

    {{- if .Validator.Inclusive -}}
        must lower or equal than {{ value .Validator.Maximum }}, actual {{ value .Value }}.
    {{- else -}}
        must lower than {{ value .Validator.Maximum }}, actual {{ value .Value }}.
    {{- end -}}

{{- end}}