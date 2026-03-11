package aesgcm

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/dreammnck/hivemind-common/generator"
	"github.com/dreammnck/hivemind-common/validator"
)

const (
	charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	length  = 12
)

type Aesgcm interface {
	GenerateIV() ([]byte, error)
	Encrypt(plaintext string, iv []byte) (string, error)
	Decrypt(encodedPayload string) (string, error)
}

var _ Aesgcm = (*aesgcm)(nil)

type AesgcmCfgs struct {
	Key string `validate:"required,len=32"`
}

type aesgcm struct {
	key []byte
}

func NewAesgcm(cfg AesgcmCfgs) (Aesgcm, error) {
	if err := validator.Validate(cfg); err != nil {
		return nil, err
	}

	return &aesgcm{
		key: []byte(cfg.Key),
	}, nil
}

// MustNewAesgcm is a convenience wrapper that panics on error.
func MustNewAesgcm(cfg AesgcmCfgs) Aesgcm {
	a, err := NewAesgcm(cfg)
	if err != nil {
		panic(err)
	}
	return a
}

// GenerateIV generates a random IV of length 12 bytes
func (a *aesgcm) GenerateIV() ([]byte, error) {
	b, err := generator.GenerateSecureString(length, charset)
	if err != nil {
		return nil, fmt.Errorf("generate secure string: %w", err)
	}
	return []byte(b), nil
}

// Encrypt encrypts the plaintext using AES-GCM with the provided IV
func (a *aesgcm) Encrypt(plaintext string, iv []byte) (string, error) {
	block, err := aes.NewCipher(a.key)
	if err != nil {
		return "", fmt.Errorf("new cipher: %w", err)
	}

	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("new GCM: %w", err)
	}

	ciphertext := aesgcm.Seal(nil, iv, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext) + "|" + base64.StdEncoding.EncodeToString(iv), nil
}

// Decrypt decrypts the ciphertext using AES-GCM with the provided IV
func (a *aesgcm) Decrypt(encodedPayload string) (string, error) {
	parts := strings.Split(string(encodedPayload), "|")
	if len(parts) != 2 {
		return "", fmt.Errorf("invalid payload format")
	}

	decoded := make([][]byte, len(parts))
	labels := []string{"ciphertext", "iv"}

	for i, part := range parts {
		data, err := base64.StdEncoding.DecodeString(part)
		if err != nil {
			return "", fmt.Errorf("decode base64 %s: %w", labels[i], err)
		}
		decoded[i] = data
	}

	ciphertext, iv := decoded[0], decoded[1]

	block, err := aes.NewCipher(a.key) // requires 32 bytes for AES-256
	if err != nil {
		return "", fmt.Errorf("new cipher: %w", err)
	}

	aesgcm, err := cipher.NewGCM(block) // GCM mode
	if err != nil {
		return "", fmt.Errorf("new GCM: %w", err)
	}

	plaintext, err := aesgcm.Open(nil, iv, ciphertext, nil)
	if err != nil {
		return "", fmt.Errorf("decrypt: %w", err)
	}

	return string(plaintext), nil
}
