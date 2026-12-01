package domain

import "reflect"

// TemplateSpec ties a template key to the data type it renders with, so passing the wrong data
// to a template is a compile error rather than a failed email at runtime.
type TemplateSpec[T any] struct {
	Key string
}

// Variables lists the exported fields of T, which are the names a template can reference.
func (TemplateSpec[T]) Variables() []string {
	t := reflect.TypeFor[T]()
	vars := make([]string, 0, t.NumField())
	for i := range t.NumField() {
		if f := t.Field(i); f.IsExported() {
			vars = append(vars, f.Name)
		}
	}
	return vars
}
