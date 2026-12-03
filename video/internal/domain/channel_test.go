package domain

import "testing"

func TestHandleRules(t *testing.T) {
	valid := []string{"janecooks", "jane.cooks", "jane_cooks", "j4n", "123", "abcdefghijabcdefghijabcdefghij"}
	invalid := []string{"", "ab", ".jane", "_jane", "jane-cooks", "jane cooks", "jané", "abcdefghijabcdefghijabcdefghijk"}

	for _, h := range valid {
		if err := ValidateHandle(h); err != nil {
			t.Errorf("%q should be valid", h)
		}
	}
	for _, h := range invalid {
		if err := ValidateHandle(h); err == nil {
			t.Errorf("%q should be invalid", h)
		}
	}
	if got := NormalizeHandle("  @JaneCooks "); got != "janecooks" {
		t.Errorf("NormalizeHandle = %q", got)
	}
}
