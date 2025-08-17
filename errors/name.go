package errors

type Name struct {
	Field struct {
		Name string
	}
}

func NewName(name string) *Name {
	result := &Name{}
	result.Field.Name = name
	return result
}

func (e *Name) Name() string {

	return e.Field.Name
}
