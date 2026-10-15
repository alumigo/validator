{{- /*gotype: github.com/alumigo/validator.ErrorValidator*/ -}}

{{define "NotEmpty" -}}
    must not empty
{{- end}}

{{define "Maximum"}}
    {{- "must lower " -}}
    {{if not .Error.Validator.Exclusive}}
        {{- "or equal " -}}
    {{end}}
    {{- "than"}} {{ .Error.Validator.Maximum -}}
    {{- "" -}}
{{end}}

{{define "Minimum"}}
    {{- "must greater " -}}
    {{if not .Error.Validator.Exclusive}}
        {{- "or equal " -}}
    {{end}}
    {{- "than"}} {{ .Error.Validator.Minimum -}}
    {{- "" -}}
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

{{define "Type"}}
    must a {{type .Get}}
{{end}}

{{define "MapItem" -}}
    map item is invalid
{{- end}}

{{define "MapKey" -}}
    map key is invalid
{{- end}}

{{define "MapLength" -}}
    map length is invalid
{{- end}}

{{define "NotNil" -}}
    must not nil
{{- end}}

{{define "SliceItem" -}}
    list item is invalid
{{- end}}

{{define "SliceLength"}}
    list length is invalid
{{end}}

{{define "StringLength"}}
    length is invalid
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
