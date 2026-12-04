package webhook

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
)

var ErrInvalidSignature = errors.New("invalid webhook signature")

func Sign(secret, body []byte) string {
	mac := hmac.New(sha256.New, secret)
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func VerifySignature(secret, body []byte, header string) error {
	// Constant-time compare: == would leak how many leading bytes matched.
	if !hmac.Equal([]byte(header), []byte(Sign(secret, body))) {
		return ErrInvalidSignature
	}
	return nil
}
