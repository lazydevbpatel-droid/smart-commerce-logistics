package infrastructure

import "testing"

func TestArgon2idHasher(t *testing.T) {
	hasher := NewArgon2idHasher()

	password := "StrongPassword123!"

	encoded, err := hasher.HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}

	if encoded == password {
		t.Fatal("password must not be stored in plain text")
	}

	match, err := hasher.VerifyPassword(password, encoded)
	if err != nil {
		t.Fatalf("VerifyPassword() error = %v", err)
	}

	if !match {
		t.Fatal("expected password verification to succeed")
	}

	match, err = hasher.VerifyPassword("WrongPassword123!", encoded)
	if err != nil {
		t.Fatalf("VerifyPassword() error = %v", err)
	}

	if match {
		t.Fatal("expected incorrect password verification to fail")
	}
}

func TestArgon2idHasherRejectsInvalidHash(t *testing.T) {
	hasher := NewArgon2idHasher()

	_, err := hasher.VerifyPassword(
		"some-password",
		"not-a-valid-hash",
	)

	if err == nil {
		t.Fatal("expected invalid hash error")
	}
}

func TestArgon2idHasherRejectsEmptyPassword(t *testing.T) {
	hasher := NewArgon2idHasher()

	_, err := hasher.HashPassword("")
	if err == nil {
		t.Fatal("expected empty password error")
	}
}
