

{{define "NotEmpty" -}}
    must not empty
{{- end}}


{{define "Maximum"}}
    {{- "must lower " -}}
    {{if not .Error.Validator.Exclusive}}
        {{- "or equal " -}}
    {{end}}
    {{- "than"}} {{ .Error.Validator.Maximum -}} {{- "" -}}
{{end}}


{{define "Minimum"}}
	{{- "must greater " -}}
	{{if not .Error.Validator.Exclusive}}
		{{- "or equal " -}}
	{{end}}
	{{- "than"}} {{ .Error.Validator.Minimum -}} {{- "" -}}
{{end}}


{{define "InList" -}}
    must one of {{join .Error.Validator.List ", " -}}
{{end}}

{{define "NotInList"}}
    must not one of {{join .Error.Validator.List ", "}}
{{end}}

{{define "Boolean"}} {{- "" -}}
    must a boolean {{value .Error.Validator.Boolean -}}
{{end}}

{{define "reflectType"}}
     must a {{type .Get -}}
{{end}}

{{define "SliceItem" -}}
    list item is invalid
{{- end}}

{{define "SliceLength"}}  {{- /*gotype: github.com/alumigo/validator/translatable.ValidatorParam*/ -}}
    list length is invalid, {{ call .Translate .Error.Previous -}}
{{end}}

{{define "StringLength"}} {{- /*gotype: github.com/alumigo/validator/translatable.ValidatorParam*/ -}}
    length is invalid, {{ call .Translate .Error.Previous -}}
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

