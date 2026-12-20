package securetoken

import "testing"

func TestGenerateAndHash(t *testing.T) {
	t.Parallel()

	first, err := Generate()
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	second, err := Generate()
	if err != nil {
		t.Fatalf("Generate second: %v", err)
	}
	if first == second {
		t.Fatalf("token harus unik")
	}
	if len(first) < 40 {
		t.Fatalf("token terlalu pendek: %d", len(first))
	}

	secret := []byte("secret-yang-cukup-panjang-untuk-uji-123")
	hash := Hash(secret, first)
	if len(hash) != 64 {
		t.Fatalf("hash length = %d, want 64", len(hash))
	}
	if hash != Hash(secret, first) {
		t.Fatalf("hash harus deterministik")
	}
	if hash == Hash([]byte("secret-lain-yang-cukup-panjang-123"), first) {
		t.Fatalf("hash harus bergantung pada secret")
	}
	if hash == Hash(secret, second) {
		t.Fatalf("hash harus bergantung pada token")
	}
}
