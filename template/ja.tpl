{{define "NotEmpty" -}}
    入力必須です
{{- end}}

{{define "Maximum"}}
    {{- if .Error.Validator.Exclusive -}}
        {{- "より小さくなければなりません" -}}
    {{- else -}}
        {{- "以下でなければなりません" -}}
    {{- end -}}
    {{- "："}} {{ .Error.Validator.Maximum -}}
    {{- "" -}}
{{end}}

{{define "Minimum"}}
    {{- if .Error.Validator.Exclusive -}}
        {{- "より大きくなければなりません" -}}
    {{- else -}}
        {{- "以上でなければなりません" -}}
    {{- end -}}
    {{- "："}} {{ .Error.Validator.Minimum -}}
    {{- "" -}}
{{end}}

{{define "InList" -}}
    次のいずれかでなければなりません: {{join .Error.Validator.List ", " -}}
{{end}}

{{define "NotInList"}}
    次のいずれかを含めてはいけません: {{join .Error.Validator.List ", "}}
{{end}}

{{define "Boolean"}} {{- "" -}}
    ブール値でなければなりません: {{value .Error.Validator.Boolean -}}
{{end}}

{{define "reflectType"}}
    {{type .Get}} 型でなければなりません
{{end}}

{{define "SliceItem" -}}
    リスト項目が無効です
{{- end}}

{{define "SliceLength"}}
{{- /*gotype: github.com/alumigo/validator/translatable.ValidatorParam*/ -}}
    リストの長さが無効です
{{end}}

{{define "StringLength"}}
{{- /*gotype: github.com/alumigo/validator/translatable.ValidatorParam*/ -}}
    長さが無効です
{{end}}

{{define "FileHeaderLength"}}
    ファイルサイズが無効です
{{end}}

{{define "Group"}}
    {{- type .Value}} が無効です
{{- end}}

{{define "GroupMap"}}
    {{type .Get}} が無効です
{{end}}

{{define "error"}}
    {{.Error}}
{{end}}
