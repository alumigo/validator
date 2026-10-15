{{define "NotEmpty" -}}
    不能为空
{{- end}}

{{define "Maximum"}}
    {{- if .Error.Validator.Exclusive -}}
        {{- "必须小于" -}}
    {{- else -}}
        {{- "必须小于或等于" -}}
    {{- end -}}
    {{- " "}} {{ .Error.Validator.Maximum -}}
    {{- "" -}}
{{end}}

{{define "Minimum"}}
    {{- if .Error.Validator.Exclusive -}}
        {{- "必须大于" -}}
    {{- else -}}
        {{- "必须大于或等于" -}}
    {{- end -}}
    {{- " "}} {{ .Error.Validator.Minimum -}}
    {{- "" -}}
{{end}}

{{define "InList" -}}
    必须为以下之一：{{join .Error.Validator.List ", " -}}
{{end}}

{{define "NotInList"}}
    不能为以下任一值：{{join .Error.Validator.List ", "}}
{{end}}

{{define "Boolean"}} {{- "" -}}
    必须为布尔值 {{value .Error.Validator.Boolean -}}
{{end}}

{{define "reflectType"}}
    必须为 {{type .Get}} 类型
{{end}}

{{define "SliceItem" -}}
    列表项无效
{{- end}}

{{define "SliceLength"}}
{{- /*gotype: github.com/alumigo/validator/translatable.ValidatorParam*/ -}}
    列表长度无效
{{end}}

{{define "StringLength"}}
{{- /*gotype: github.com/alumigo/validator/translatable.ValidatorParam*/ -}}
    长度无效
{{end}}

{{define "FileHeaderLength"}}
    文件大小无效
{{end}}

{{define "Group"}}
    {{- type .Value}} 无效
{{- end}}

{{define "GroupMap"}}
    {{type .Get}} 无效
{{end}}

{{define "error"}}
    {{.Error}}
{{end}}
