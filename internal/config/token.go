package config

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"strings"

	hypeerrors "github.com/jeskesolutions/hypehost-cli/internal/errors"
)

const (
	tokenVersion    = "v1:"
	tokenSaltSize   = 16
	tokenIterations = 600_000
	tokenKeySize    = 32
	tokenContext    = "hypehost-cli/config/token/v1"
)

// EncryptToken seals the token with the passphrase and returns a versioned
// value suitable for storage in Settings.EncryptedToken.
func EncryptToken(token, passphrase string) (string, error) {
	if token == "" || passphrase == "" {
		return "", hypeerrors.New(hypeerrors.ErrEncryptToken, "token and passphrase are required")
	}

	salt := make([]byte, tokenSaltSize)
	_, _ = rand.Read(salt)
	gcm, err := tokenCipher(passphrase, salt)

	if err != nil {
		return "", hypeerrors.Wrap(err, hypeerrors.ErrEncryptToken, "")
	}

	data := gcm.Seal(salt, nil, []byte(token), []byte(tokenContext))

	return tokenVersion + base64.RawStdEncoding.EncodeToString(data), nil
}

// DecryptToken opens a value from EncryptToken. An invalid value or passphrase
// returns an error that matches ErrUnlockToken.
func DecryptToken(encrypted, passphrase string) (string, error) {
	value, ok := strings.CutPrefix(encrypted, tokenVersion)

	if !ok || passphrase == "" {
		return "", hypeerrors.ErrUnlockToken
	}

	data, err := base64.RawStdEncoding.DecodeString(value)

	if err != nil || len(data) <= tokenSaltSize {
		return "", &hypeerrors.Error{Kind: hypeerrors.ErrUnlockToken, Message: "invalid encrypted token", Cause: err}
	}

	gcm, err := tokenCipher(passphrase, data[:tokenSaltSize])

	if err != nil {
		return "", hypeerrors.Wrap(err, hypeerrors.ErrUnlockToken, "")
	}

	plain, err := gcm.Open(nil, nil, data[tokenSaltSize:], []byte(tokenContext))

	if err != nil {
		return "", hypeerrors.Wrap(err, hypeerrors.ErrUnlockToken, "")
	}

	defer clear(plain)

	return string(plain), nil
}

func tokenCipher(passphrase string, salt []byte) (cipher.AEAD, error) {
	key, err := pbkdf2.Key(sha256.New, passphrase, salt, tokenIterations, tokenKeySize)

	if err != nil {
		return nil, err
	}

	defer clear(key)
	block, err := aes.NewCipher(key)

	if err != nil {
		return nil, err
	}

	return cipher.NewGCMWithRandomNonce(block)
}
