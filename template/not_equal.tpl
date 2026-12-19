{{- /*gotype: github.com/alumigo/validator/errors.Validator*/ -}}

{{define "en" -}}
    must equal to {{value .Validator.Value}}, given {{value .Value}}.
{{- end}}

