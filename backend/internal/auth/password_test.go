package auth

import "testing"

func TestHashPasswordRoundTrip(t *testing.T) {
	hash, err := HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if hash == "" {
		t.Fatal("expected a non-empty hash")
	}
	if hash == "correct horse battery staple" {
		t.Fatal("password was stored in plaintext")
	}

	ok, err := VerifyPassword("correct horse battery staple", hash)
	if err != nil {
		t.Fatalf("VerifyPassword: %v", err)
	}
	if !ok {
		t.Fatal("correct password did not verify")
	}
}

func TestVerifyPasswordRejectsWrongPassword(t *testing.T) {
	hash, err := HashPassword("right password")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}

	ok, err := VerifyPassword("wrong password", hash)
	if err != nil {
		t.Fatalf("VerifyPassword: %v", err)
	}
	if ok {
		t.Fatal("wrong password verified")
	}
}

func TestHashPasswordUsesUniqueSalt(t *testing.T) {
	first, err := HashPassword("same password")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	second, err := HashPassword("same password")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if first == second {
		t.Fatal("two hashes of the same password are identical; salt is not random")
	}
}

func TestVerifyPasswordRejectsMalformedHash(t *testing.T) {
	// Unkeyed pairs keep this list free of struct-field alignment.
	cases := [][2]string{
		{"empty", ""},
		{"not phc", "plaintext"},
		{"wrong algorithm", "$argon2i$v=19$m=65536,t=3,p=2$c2FsdA$aGFzaA"},
		{"too few fields", "$argon2id$v=19$m=65536,t=3,p=2$c2FsdA"},
		{"bad base64 salt", "$argon2id$v=19$m=65536,t=3,p=2$!!!!$aGFzaA"},
		{"bad params", "$argon2id$v=19$nonsense$c2FsdA$aGFzaA"},
	}

	for _, tc := range cases {
		t.Run(tc[0], func(t *testing.T) {
			ok, err := VerifyPassword("whatever", tc[1])
			if err == nil && ok {
				t.Fatal("malformed hash was accepted as a match")
			}
		})
	}
}

func TestValidate(t *testing.T) {
	cases := []struct {
		name     string
		email    string
		password string
		want     error
	}{
		{"valid", "konjo@example.com", "longenough", nil},
		{"empty email", "", "longenough", ErrInvalidEmail},
		{"no at sign", "konjo.example.com", "longenough", ErrInvalidEmail},
		{"display name form", "Konjo <konjo@example.com>", "longenough", ErrInvalidEmail},
		{"short password", "konjo@example.com", "short", ErrWeakPassword},
		{"exactly eight", "konjo@example.com", "12345678", nil},
		{"too long", "konjo@example.com", longPassword(513), ErrPasswordTooLong},
		{"at limit", "konjo@example.com", longPassword(512), nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validate(tc.email, tc.password)
			if err != tc.want {
				t.Fatalf("validate(%q, %d chars) = %v, want %v", tc.email, len(tc.password), err, tc.want)
			}
		})
	}
}

func TestNormalizeEmail(t *testing.T) {
	got := normalizeEmail("  Konjo@Example.COM  ")
	if want := "konjo@example.com"; got != want {
		t.Fatalf("normalizeEmail = %q, want %q", got, want)
	}
}

func longPassword(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = 'a'
	}
	return string(b)
}
