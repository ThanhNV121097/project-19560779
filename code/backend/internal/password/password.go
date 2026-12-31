// Package password hashes and checks the passwords people sign in with.
// A password is never stored, logged or compared as itself.
package password

import (
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

// Cost is bcrypt's work factor: above the library's default of 10, so a
// stolen table costs four times as much to guess through.
const Cost = 12

// MinLength is the shortest password accepted. bcrypt reads at most 72 bytes,
// so a longer password is pre-hashed with SHA-256 rather than silently cut or
// refused: a 100-character password, which can be over 72 bytes, still hashes.
const (
	MinLength = 8
	MaxBytes  = 72
)

// ErrTooShort is returned for a password under MinLength characters.
var ErrTooShort = errors.New("the password must be at least 8 characters")

// prepare is what bcrypt is given: the password itself, or when bcrypt would
// cut it, its SHA-256 (44 base64 characters, no NUL byte).
func prepare(plain string) []byte {
	if len(plain) <= MaxBytes {
		return []byte(plain)
	}
	sum := sha256.Sum256([]byte(plain))
	return []byte(base64.StdEncoding.EncodeToString(sum[:]))
}

// Hash returns what is stored in place of the password.
func Hash(plain string) (string, error) {
	if utf8.RuneCountInString(plain) < MinLength {
		return "", ErrTooShort
	}
	h, err := bcrypt.GenerateFromPassword(prepare(plain), Cost)
	return string(h), err
}

// Check reports whether plain is the password behind hash, in constant time.
func Check(hash, plain string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), prepare(plain)) == nil
}
