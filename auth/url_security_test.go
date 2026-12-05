package auth

import (
	"errors"
	"testing"
	"time"
)

func TestSignedURLRejectsMalformedQuery(t *testing.T) {
	secret := []byte("secret")
	signed, err := SignURL("/media?file=a.mp4", secret, time.Hour)
	if err != nil {
		t.Fatalf("SignURL: %v", err)
	}
	if err := VerifyURL(signed, secret); err != nil {
		t.Fatalf("valid URL: %v", err)
	}
	if err := VerifyURL(signed+"&evil=%zz", secret); !errors.Is(err, ErrMalformedURL) {
		t.Fatalf("malformed query error = %v, want ErrMalformedURL", err)
	}
	if err := VerifyURL(signed+"&evil=1", secret); !errors.Is(err, ErrInvalidURLSignature) {
		t.Fatalf("extra parameter error = %v, want ErrInvalidURLSignature", err)
	}
	if _, err := SignURL("/media?evil=%zz", secret, time.Hour); !errors.Is(err, ErrMalformedURL) {
		t.Fatalf("SignURL malformed error = %v, want ErrMalformedURL", err)
	}
}
