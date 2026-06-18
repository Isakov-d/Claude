// Package codes handles access-code generation, normalization, keyed hashing,
// and the reversible "sealing" used only to hold plaintext between generation
// and the single export. Plaintext is never persisted in cleartext.
package codes

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
)

// Alphabet is an unambiguous set (no I, L, O, 0, 1). 31 symbols.
const Alphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"

// Prefix is the human-recognizable brand prefix. It is constant and therefore
// adds no entropy, but it helps users and support recognize a valid code.
const Prefix = "RUVA"

const (
	groups       = 3 // number of random groups
	groupLen     = 5 // characters per group => 15 random chars total
	randomLength = groups * groupLen
)

// New returns a fresh code in display form (RUVA-XXXXX-XXXXX-XXXXX) and its
// normalized form (used for hashing/lookup).
func New() (display string, normalized string, err error) {
	raw := make([]byte, randomLength)
	for i := range raw {
		idx, e := randIndex(len(Alphabet))
		if e != nil {
			return "", "", e
		}
		raw[i] = Alphabet[idx]
	}
	parts := make([]string, 0, groups+1)
	parts = append(parts, Prefix)
	for g := 0; g < groups; g++ {
		parts = append(parts, string(raw[g*groupLen:(g+1)*groupLen]))
	}
	display = strings.Join(parts, "-")
	return display, Normalize(display), nil
}

// randIndex returns a uniformly random integer in [0,n) using a CSPRNG with
// rejection sampling to avoid modulo bias.
func randIndex(n int) (int, error) {
	if n <= 0 || n > 256 {
		return 0, errors.New("codes: invalid alphabet size")
	}
	max := 256 - (256 % n) // largest multiple of n that fits in a byte
	var b [1]byte
	for {
		if _, err := rand.Read(b[:]); err != nil {
			return 0, err
		}
		if int(b[0]) < max {
			return int(b[0]) % n, nil
		}
	}
}

// Normalize uppercases the input and strips everything that is not A-Z or 0-9.
// Dashes, spaces and the like are removed so that "ruva-abcde-..." and
// "RUVA ABCDE ..." map to the same canonical value.
func Normalize(s string) string {
	s = strings.ToUpper(s)
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// PrefixOf returns "RUVA-<group1>" — a non-secret identifier safe for support
// and admin lookups.
func PrefixOf(display string) string {
	parts := strings.Split(display, "-")
	if len(parts) < 2 {
		return Prefix
	}
	return parts[0] + "-" + parts[1]
}

// MaskedOf reveals only the first group; the remaining groups are masked.
func MaskedOf(display string) string {
	parts := strings.Split(display, "-")
	if len(parts) < 2 {
		return Prefix
	}
	masked := []string{parts[0], parts[1]}
	for i := 2; i < len(parts); i++ {
		masked = append(masked, strings.Repeat("*", len(parts[i])))
	}
	return strings.Join(masked, "-")
}

// HMAC computes HMAC-SHA256(key, data). Used for both lookup_index and
// code_hash with two different server peppers.
func HMAC(key, data []byte) []byte {
	m := hmac.New(sha256.New, key)
	m.Write(data)
	return m.Sum(nil)
}

// DeriveKey turns an arbitrary-length secret string into a fixed 32-byte key,
// suitable for AES-256.
func DeriveKey(secret string) []byte {
	sum := sha256.Sum256([]byte(secret))
	return sum[:]
}

// Seal encrypts plaintext with AES-256-GCM. Output is nonce||ciphertext.
// Used only to hold codes between generation and the one-time export.
func Seal(key, plaintext []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return gcm.Seal(nonce, nonce, plaintext, nil), nil
}

// Open reverses Seal.
func Open(key, blob []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(blob) < gcm.NonceSize() {
		return nil, fmt.Errorf("codes: sealed blob too short")
	}
	nonce, ct := blob[:gcm.NonceSize()], blob[gcm.NonceSize():]
	return gcm.Open(nil, nonce, ct, nil)
}
