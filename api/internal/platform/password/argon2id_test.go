package password

import (
	"errors"
	"strings"
	"testing"
)

func TestHashAndVerify(t *testing.T) {
	t.Parallel()

	hash, err := Hash("kata-sandi-panjang-123")
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}
	if !strings.HasPrefix(hash, "$argon2id$v=19$") {
		t.Fatalf("unexpected hash format: %q", hash)
	}
	ok, err := Verify("kata-sandi-panjang-123", hash)
	if err != nil || !ok {
		t.Fatalf("Verify correct = %v, %v", ok, err)
	}
	ok, err = Verify("kata-sandi-salah-123", hash)
	if err != nil || ok {
		t.Fatalf("Verify wrong = %v, %v", ok, err)
	}
}

func TestHashUsesUniqueSalt(t *testing.T) {
	t.Parallel()

	first, err := Hash("password-sama-123")
	if err != nil {
		t.Fatalf("Hash first: %v", err)
	}
	second, err := Hash("password-sama-123")
	if err != nil {
		t.Fatalf("Hash second: %v", err)
	}
	if first == second {
		t.Fatalf("dua hash dengan password sama tidak boleh identik")
	}
}

func TestVerifyMalformedHash(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		encoded string
	}{
		{name: "empty", encoded: ""},
		{name: "not argon2", encoded: "$2b$12$abcdefghijklmnopqrstuv"},
		{name: "truncated", encoded: "$argon2id$v=19$m=19456,t=2,p=1$c2FsdA"},
		{name: "bad base64", encoded: "$argon2id$v=19$m=19456,t=2,p=1$!!!$!!!"},
		{name: "zero params", encoded: "$argon2id$v=19$m=0,t=0,p=0$c2FsdA$a2V5"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := Verify("apa-saja-12345", tt.encoded)
			if err == nil {
				t.Fatalf("expected error for malformed hash")
			}
		})
	}
}

func TestVerifyIncompatibleVersion(t *testing.T) {
	t.Parallel()

	_, err := Verify("apa-saja-12345", "$argon2id$v=16$m=19456,t=2,p=1$c2FsdA$a2V5")
	if !errors.Is(err, ErrIncompatibleVersion) {
		t.Fatalf("err = %v, want ErrIncompatibleVersion", err)
	}
}
