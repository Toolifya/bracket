package auth

import (
	"errors"
	"strings"
	"testing"
)

func TestHashAndVerify(t *testing.T) {
	hasher := &Hasher{Iterations: 2}
	hash, err := hasher.Hash("correct horse battery staple")
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}
	if !strings.HasPrefix(hash, passwordAlgorithm+"$") {
		t.Fatalf("hash = %q", hash)
	}
	ok, err := hasher.Verify("correct horse battery staple", hash)
	if err != nil || !ok {
		t.Fatalf("Verify = %v, %v", ok, err)
	}
	ok, err = hasher.Verify("wrong", hash)
	if err != nil || ok {
		t.Fatalf("wrong password Verify = %v, %v", ok, err)
	}
}

func TestHashUsesUniqueSalt(t *testing.T) {
	hasher := &Hasher{Iterations: 2}
	first, err := hasher.Hash("same")
	if err != nil {
		t.Fatal(err)
	}
	second, err := hasher.Hash("same")
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Fatal("hashes must differ because salts are random")
	}
}

func TestPackageHashAndVerify(t *testing.T) {
	hash, err := Hash("secret")
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}
	ok, err := Verify("secret", hash)
	if err != nil || !ok {
		t.Fatalf("Verify = %v, %v", ok, err)
	}
}

func TestVerifyRejectsMalformedHash(t *testing.T) {
	inputs := []string{
		"",
		"plain",
		"pbkdf2-sha256$0$c2FsdA$a2V5",
		"pbkdf2-sha256$abc$c2FsdA$a2V5",
		"pbkdf2-sha256$1$$a2V5",
		"pbkdf2-sha256$1$c2FsdA$",
		"pbkdf2-sha256$10000001$c2FsdA$a2V5",
		"bcrypt$1$c2FsdA$a2V5",
	}
	for _, input := range inputs {
		ok, err := Verify("password", input)
		if ok || !errors.Is(err, ErrInvalidHash) {
			t.Errorf("Verify(%q) = %v, %v", input, ok, err)
		}
	}
}

func TestHasherRejectsInvalidParameters(t *testing.T) {
	for _, hasher := range []*Hasher{
		{Iterations: -1},
		{Iterations: maxPasswordRounds + 1},
		{KeyLength: -1},
		{KeyLength: maxPasswordKey + 1},
		{SaltLength: -1},
		{SaltLength: maxPasswordSalt + 1},
	} {
		if _, err := hasher.Hash("password"); !errors.Is(err, ErrInvalidHashParams) {
			t.Errorf("Hash with %+v error = %v", hasher, err)
		}
	}
}
