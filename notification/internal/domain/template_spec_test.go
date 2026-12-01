package domain

import (
	"slices"
	"testing"
)

func TestTemplateSpecVariablesListExportedFields(t *testing.T) {
	type data struct {
		Name     string
		Email    string
		internal string
	}

	got := TemplateSpec[data]{Key: "test"}.Variables()
	want := []string{"Name", "Email"}

	if !slices.Equal(got, want) {
		t.Fatalf("Variables() = %v, want %v", got, want)
	}
}
