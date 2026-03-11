package firestore

import "testing"

func TestConfigValidate(t *testing.T) {
	t.Run("missing project id", func(t *testing.T) {
		cfg := Config{}
		if err := cfg.Validate(); err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("conflicting credentials", func(t *testing.T) {
		cfg := Config{
			ProjectID:       "p",
			CredentialsFile: "creds.json",
			CredentialsJSON: []byte("{}"),
		}
		if err := cfg.Validate(); err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("valid emulator config", func(t *testing.T) {
		cfg := Config{ProjectID: "p", EmulatorHost: "localhost:8080"}
		if err := cfg.Validate(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})
}

func TestShouldUseNamedDatabase(t *testing.T) {
	t.Run("empty uses default", func(t *testing.T) {
		_, ok := shouldUseNamedDatabase("")
		if ok {
			t.Fatal("expected default database")
		}
	})

	t.Run("whitespace uses default", func(t *testing.T) {
		_, ok := shouldUseNamedDatabase("   ")
		if ok {
			t.Fatal("expected default database")
		}
	})

	t.Run("default constant uses default", func(t *testing.T) {
		_, ok := shouldUseNamedDatabase("(default)")
		if ok {
			t.Fatal("expected default database")
		}
	})

	t.Run("named database uses NewClientWithDatabase", func(t *testing.T) {
		db, ok := shouldUseNamedDatabase("mydb")
		if !ok {
			t.Fatal("expected named database")
		}
		if db != "mydb" {
			t.Fatalf("expected mydb but got %q", db)
		}
	})
}
