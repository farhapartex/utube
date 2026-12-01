package opaquetoken

import (
	"net/url"
	"testing"
)

func TestNewTokenIsRandomURLSafeAndHashed(t *testing.T) {
	a, err := New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	b, _ := New()

	if a.Raw == b.Raw {
		t.Fatal("tokens must be random")
	}
	if url.QueryEscape(a.Raw) != a.Raw {
		t.Errorf("raw token %q is not URL safe", a.Raw)
	}
	if a.Hash != Hash(a.Raw) || len(a.Hash) != 64 {
		t.Errorf("hash %q does not match the raw token", a.Hash)
	}
	if a.Hash == a.Raw {
		t.Error("hash must differ from the raw token")
	}
}
