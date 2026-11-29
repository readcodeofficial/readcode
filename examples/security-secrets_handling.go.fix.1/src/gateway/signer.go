package gateway

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
)

var ErrBadSignature = errors.New("signature mismatch")

// Sign returns the hex HMAC-SHA256 of body under the secret.
func Sign(key Secret, body []byte) string {
	mac := hmac.New(sha256.New, []byte(key.Reveal()))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

// VerifyCallback checks a delivery-receipt callback from the gateway.
func VerifyCallback(key Secret, body []byte, signature string) error {
	want := []byte(Sign(key, body))
	if subtle.ConstantTimeCompare(want, []byte(signature)) != 1 {
		return ErrBadSignature
	}
	return nil
}
