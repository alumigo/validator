{{- /*gotype: github.com/alumigo/validator/errors.Validator*/ -}}

{{define "en" -}}
    must not equal to {{value .Validator.Value}}, given {{value .Value}}.
{{- end}}

