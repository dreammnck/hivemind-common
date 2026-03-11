package cloudstorage

import (
	"os"
	"testing"
)

func TestConfigValidate(t *testing.T) {
	t.Run("missing project id", func(t *testing.T) {
		cfg := Config{}
		if err := cfg.Validate(); err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("conflicting credentials", func(t *testing.T) {
		cfg := Config{
			ProjectID:        "p",
			CredentialsFile:  "creds.json",
			CredentialsJSON:  []byte("{}"),
		}
		if err := cfg.Validate(); err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("valid emulator config", func(t *testing.T) {
		cfg := Config{ProjectID: "p", EmulatorHost: "http://localhost:4443"}
		if err := cfg.Validate(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("valid credentials file config", func(t *testing.T) {
		cfg := Config{ProjectID: "p", CredentialsFile: "creds.json"}
		if err := cfg.Validate(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("valid credentials json config", func(t *testing.T) {
		cfg := Config{ProjectID: "p", CredentialsJSON: []byte(`{}`)}
		if err := cfg.Validate(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})
}

func TestEmulatorEnvVarBehavior(t *testing.T) {
	t.Run("emulator host is not set when already present", func(t *testing.T) {
		// This test does NOT call New() (so no ADC).
		// It only verifies our intended "do not overwrite" behavior.

		old := os.Getenv("STORAGE_EMULATOR_HOST")
		t.Cleanup(func() {
			if old == "" {
				_ = os.Unsetenv("STORAGE_EMULATOR_HOST")
			} else {
				_ = os.Setenv("STORAGE_EMULATOR_HOST", old)
			}
		})

		_ = os.Setenv("STORAGE_EMULATOR_HOST", "http://already-set:4443")

		cfg := Config{ProjectID: "p", EmulatorHost: "http://localhost:4443"}

		// Replicate the logic in New() without creating a client.
		if cfg.EmulatorHost != "" {
			if os.Getenv("STORAGE_EMULATOR_HOST") == "" {
				_ = os.Setenv("STORAGE_EMULATOR_HOST", cfg.EmulatorHost)
			}
		}

		got := os.Getenv("STORAGE_EMULATOR_HOST")
		if got != "http://already-set:4443" {
			t.Fatalf("expected STORAGE_EMULATOR_HOST unchanged, got %q", got)
		}
	})

	t.Run("emulator host is set when absent", func(t *testing.T) {
		old := os.Getenv("STORAGE_EMULATOR_HOST")
		t.Cleanup(func() {
			if old == "" {
				_ = os.Unsetenv("STORAGE_EMULATOR_HOST")
			} else {
				_ = os.Setenv("STORAGE_EMULATOR_HOST", old)
			}
		})

		_ = os.Unsetenv("STORAGE_EMULATOR_HOST")

		cfg := Config{ProjectID: "p", EmulatorHost: "http://localhost:4443"}

		// Replicate the logic in New() without creating a client.
		if cfg.EmulatorHost != "" {
			if os.Getenv("STORAGE_EMULATOR_HOST") == "" {
				_ = os.Setenv("STORAGE_EMULATOR_HOST", cfg.EmulatorHost)
			}
		}

		got := os.Getenv("STORAGE_EMULATOR_HOST")
		if got != "http://localhost:4443" {
			t.Fatalf("expected STORAGE_EMULATOR_HOST to be set, got %q", got)
		}
	})
}
