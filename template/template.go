package template

import _ "embed"

//go:embed boolean.tpl
var Boolean string

//go:embed in_list.tpl
var InList string

//go:embed map_item.tpl
var MapItem string

//go:embed map_key.tpl
var MapKey string

//go:embed string_length.tpl
var StringLength string

//go:embed slice_length.tpl
var SliceLength string

//go:embed slice_item.tpl
var SliceItem string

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

//go:embed map_length.tpl
var MapLength string

//go:embed type.tpl
var Type string

//go:embed en.tpl
var En string

//go:embed ja.tpl
var Ja string

//go:embed zh.tpl
var Zh string
