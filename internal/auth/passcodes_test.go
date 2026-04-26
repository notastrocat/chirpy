package auth

import (
	"testing"
)

func TestHashPassword(t *testing.T) {
	password := "mySecurePassword123!"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}

	if hash == "" {
		t.Error("expected non-empty hash")
	}

	if hash == password {
		t.Error("hash should not equal the plaintext password")
	}
}

func TestHashPasswordEmptyString(t *testing.T) {
	hash, err := HashPassword("")
	if err != nil {
		t.Fatalf("HashPassword should handle empty string: %v", err)
	}

	if hash == "" {
		t.Error("expected non-empty hash even for empty password")
	}
}

func TestHashPasswordDifferentHashes(t *testing.T) {
	password := "samePassword"

	hash1, err := HashPassword(password)
	if err != nil {
		t.Fatalf("First HashPassword call failed: %v", err)
	}

	hash2, err := HashPassword(password)
	if err != nil {
		t.Fatalf("Second HashPassword call failed: %v", err)
	}

	if hash1 == hash2 {
		t.Error("hashing the same password twice should produce different hashes (due to salt)")
	}
}

func TestCheckPasswordHash(t *testing.T) {
	password := "correctPassword123"
	hash, _ := HashPassword(password)

	isValid, err := CheckPasswordHash(password, hash)
	if err != nil {
		t.Fatalf("CheckPasswordHash failed: %v", err)
	}

	if !isValid {
		t.Error("CheckPasswordHash should return true for correct password")
	}
}

func TestCheckPasswordHashWrongPassword(t *testing.T) {
	password := "correctPassword123"
	wrongPassword := "wrongPassword456"

	hash, _ := HashPassword(password)

	isValid, err := CheckPasswordHash(wrongPassword, hash)
	if err != nil {
		t.Fatalf("CheckPasswordHash failed: %v", err)
	}

	if isValid {
		t.Error("CheckPasswordHash should return false for incorrect password")
	}
}

func TestCheckPasswordHashEmptyPassword(t *testing.T) {
	password := "testPassword"
	hash, _ := HashPassword(password)

	isValid, err := CheckPasswordHash("", hash)
	if err != nil {
		t.Fatalf("CheckPasswordHash failed: %v", err)
	}

	if isValid {
		t.Error("CheckPasswordHash should return false for empty password when hash is for non-empty password")
	}
}

func TestCheckPasswordHashInvalidHash(t *testing.T) {
	password := "testPassword"
	invalidHash := "notAValidHash"

	isValid, err := CheckPasswordHash(password, invalidHash)
	if err == nil {
		t.Error("CheckPasswordHash should return error for invalid hash format")
	}

	if isValid {
		t.Error("CheckPasswordHash should return false when error occurs")
	}
}

func TestCheckPasswordHashEmptyHash(t *testing.T) {
	password := "testPassword"
	emptyHash := ""

	isValid, err := CheckPasswordHash(password, emptyHash)
	if err == nil {
		t.Error("CheckPasswordHash should return error for empty hash")
	}

	if isValid {
		t.Error("CheckPasswordHash should return false when error occurs")
	}
}

func TestPasswordHashingWithSpecialCharacters(t *testing.T) {
	passwords := []string{
		"p@ssw0rd!#$%",
		"🔐secure🔒",
		"pass\nword\twith\rcontrol",
		"very" + string(rune(0)) + "null",
	}

	for _, password := range passwords {
		hash, err := HashPassword(password)
		if err != nil {
			t.Fatalf("HashPassword failed for password with special chars: %v", err)
		}

		isValid, err := CheckPasswordHash(password, hash)
		if err != nil {
			t.Fatalf("CheckPasswordHash failed: %v", err)
		}

		if !isValid {
			t.Errorf("CheckPasswordHash failed for password: %q", password)
		}
	}
}

func TestPasswordHashingWithLongPassword(t *testing.T) {
	// Test with a very long password
	password := "a"
	for i := 0; i < 1000; i++ {
		password += "a"
	}

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword failed with long password: %v", err)
	}

	isValid, err := CheckPasswordHash(password, hash)
	if err != nil {
		t.Fatalf("CheckPasswordHash failed with long password: %v", err)
	}

	if !isValid {
		t.Error("CheckPasswordHash should work with very long passwords")
	}
}
