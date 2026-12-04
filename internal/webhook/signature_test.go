package webhook

import (
	"errors"
	"testing"
)

func TestVerifySignature(t *testing.T) {
	secret := []byte("s3cret")
	body := []byte(`{"action":"opened"}`)
	valid := Sign(secret, body)

	tests := []struct {
		name   string
		secret []byte
		body   []byte
		header string
		want   error
	}{
		{"valid", secret, body, valid, nil},
		{"wrong secret", []byte("other"), body, valid, ErrInvalidSignature},
		{"tampered body", secret, []byte(`{"action":"closed"}`), valid, ErrInvalidSignature},
		{"empty header", secret, body, "", ErrInvalidSignature},
		{"missing prefix", secret, body, valid[len("sha256="):], ErrInvalidSignature},
		{"not hex", secret, body, "sha256=zzzz", ErrInvalidSignature},
		{"truncated", secret, body, valid[:len(valid)-2], ErrInvalidSignature},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := VerifySignature(tc.secret, tc.body, tc.header)
			if !errors.Is(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}
