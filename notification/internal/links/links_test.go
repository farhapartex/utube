package links

import "testing"

func TestBuilder(t *testing.T) {
	cases := []struct {
		base, wantActivation, wantLogin string
	}{
		{"http://localhost:3000", "http://localhost:3000/activate?token=abc-_123", "http://localhost:3000/login"},
		{"https://app.utube.dev/web", "https://app.utube.dev/web/activate?token=abc-_123", "https://app.utube.dev/web/login"},
	}

	for _, tc := range cases {
		b, err := NewBuilder(tc.base)
		if err != nil {
			t.Fatalf("NewBuilder(%q): %v", tc.base, err)
		}
		if got := b.ActivationURL("abc-_123"); got != tc.wantActivation {
			t.Errorf("ActivationURL = %q, want %q", got, tc.wantActivation)
		}
		if got := b.LoginURL(); got != tc.wantLogin {
			t.Errorf("LoginURL = %q, want %q", got, tc.wantLogin)
		}
	}
}

func TestNewBuilderRejectsRelativeURL(t *testing.T) {
	for _, base := range []string{"", "localhost:3000", "/app"} {
		if _, err := NewBuilder(base); err == nil {
			t.Errorf("NewBuilder(%q) must fail", base)
		}
	}
}
