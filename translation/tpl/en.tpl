

{{define "NotEmpty" -}}
    must not empty
{{- end}}


{{define "Maximum"}}
    {{- "must lower " -}}
    {{if not .Validator.Exclusive}}
        {{- "or equal " -}}
    {{end}}
    {{- "than"}} {{.Validator.Maximum -}} {{- "" -}}
{{end}}


{{define "Minimum"}}
	{{- "must greater " -}}
	{{if not .Validator.Exclusive}}
		{{- "or equal " -}}
	{{end}}
	{{- "than"}} {{.Validator.Minimum -}} {{- "" -}}
{{end}}


{{define "InList" -}}
    must one of {{join .Validator.List ", " -}}
{{end}}

{{define "NotInList"}}
    must not one of {{join .Validator.List ", "}}
{{end}}

{{define "Boolean"}} {{- "" -}}
    must a {{value .Validator.Boolean -}}
{{end}}

{{define "reflectType"}}
     must a {{type .Get -}}
{{end}}

{{define "SliceItem" -}}
    list item is invalid
{{- end}}

{{define "SliceLength"}}  {{- /*gotype: github.com/aeralia/validator/errors.Validator*/ -}}
    list length is invalid, {{translate .Previous.Validator.Name .Previous -}}
{{end}}

{{define "StringLength"}} {{- /*gotype: github.com/aeralia/validator/errors.Validator*/ -}}
    length is invalid, {{translate .Previous.Validator.Name .Previous -}}
{{end}}

{{define "FileHeaderLength"}}
    file size is invalid
{{end}}

{{define "Group"}}
    {{- type .Value}} is invalid
{{- end}}

{{define "GroupMap"}}
    {{type .Get}} is invalid
{{end}}

{{define "error"}}
    {{.Error}}
{{end}}

