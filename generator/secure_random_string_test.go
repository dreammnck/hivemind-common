package generator

import (
	"crypto/rand"
	"errors"
	"strings"
	"testing"
)

func TestGenerateSecureString(t *testing.T) {
	original := randReader
	defer func() { randReader = original }()

	t.Run("success", func(t *testing.T) {
		randReader = rand.Reader // default reader
		s, err := GenerateSecureString(16, "abc123")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(s) != 16 {
			t.Errorf("expected length 16, got %d", len(s))
		}
	})

	t.Run("empty charset", func(t *testing.T) {
		_, err := GenerateSecureString(10, "")
		if err == nil || !strings.Contains(err.Error(), "charset") {
			t.Errorf("expected error for empty charset")
		}
	})

	t.Run("zero length", func(t *testing.T) {
		_, err := GenerateSecureString(0, "abc")
		if err == nil || !strings.Contains(err.Error(), "length") {
			t.Errorf("expected error for zero length")
		}
	})

	t.Run("rand read error", func(t *testing.T) {
		randReader = fakeFailReader{}
		_, err := GenerateSecureString(5, "abc")
		if err == nil || !strings.Contains(err.Error(), "forced error") {
			t.Errorf("expected read error, got %v", err)
		}
	})

}

type fakeFailReader struct{}

func (fakeFailReader) Read(p []byte) (int, error) {
	return 0, errors.New("forced error")
}

const charset = "abcdefghijklmnopqrstuvwxyz0123456789"

func BenchmarkGenerateSecureString(b *testing.B) {
	for b.Loop() {
		_, err := GenerateSecureString(32, charset)
		if err != nil {
			b.Fatal(err)
		}
	}
}
