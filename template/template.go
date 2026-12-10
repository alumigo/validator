package template

import _ "embed"

//go:embed boolean.tpl
var Boolean string

//go:embed in_list.tpl
var InList string

//go:embed length.tpl
var Length string

//go:embed not_nil.tpl
var NotNil string

//go:embed not_in_list.tpl
var NotInList string

//go:embed not_empty.tpl
var NotEmpty string

//go:embed maximum.tpl
var Maximum string

//go:embed minimum.tpl
var Minimum string

//go:embed file_header_length.tpl
var FileHeaderLength string

//go:embed file_header_type.tpl
var FileHeaderType string

//go:embed email.tpl
var Email string
