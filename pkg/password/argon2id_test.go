package password

import (
	"errors"
	"strings"
	"testing"
)

// cheap parameters keep the tests fast; the format and logic are the same as production
var testParams = Params{Memory: 1024, Iterations: 1, Parallelism: 1, SaltLength: 16, KeyLength: 32}

func TestHashAndVerify(t *testing.T) {
	h := NewHasher(testParams)

	encoded, err := h.Hash("correct horse battery staple")
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}
	if !strings.HasPrefix(encoded, "$argon2id$v=19$m=1024,t=1,p=1$") {
		t.Fatalf("unexpected encoding %q", encoded)
	}

	if err := h.Verify("correct horse battery staple", encoded); err != nil {
		t.Errorf("Verify(correct) = %v, want nil", err)
	}
	if err := h.Verify("wrong password", encoded); !errors.Is(err, ErrMismatch) {
		t.Errorf("Verify(wrong) = %v, want ErrMismatch", err)
	}
}

func TestHashUsesRandomSalt(t *testing.T) {
	h := NewHasher(testParams)

	a, _ := h.Hash("same password")
	b, _ := h.Hash("same password")
	if a == b {
		t.Fatal("two hashes of the same password must differ")
	}
}

func TestVerifyUsesParamsStoredInHash(t *testing.T) {
	old, _ := NewHasher(testParams).Hash("secret")

	stronger := NewHasher(Params{Memory: 2048, Iterations: 2, Parallelism: 1, SaltLength: 16, KeyLength: 32})
	if err := stronger.Verify("secret", old); err != nil {
		t.Fatalf("hash created with older params must still verify: %v", err)
	}
}

func TestVerifyRejectsMalformedHash(t *testing.T) {
	h := NewHasher(testParams)

	for _, encoded := range []string{
		"",
		"plain-text",
		"$argon2i$v=19$m=1024,t=1,p=1$c2FsdA$aGFzaA",
		"$argon2id$v=18$m=1024,t=1,p=1$c2FsdA$aGFzaA",
		"$argon2id$v=19$m=x,t=1,p=1$c2FsdA$aGFzaA",
		"$argon2id$v=19$m=1024,t=1,p=1$!!!$aGFzaA",
	} {
		if err := h.Verify("secret", encoded); !errors.Is(err, ErrInvalidFormat) {
			t.Errorf("Verify(%q) = %v, want ErrInvalidFormat", encoded, err)
		}
	}
}
