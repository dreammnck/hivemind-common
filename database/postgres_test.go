package database

import "testing"

func TestPostgresConfigDatabaseURL(t *testing.T) {
	t.Run("defaults port to 5432", func(t *testing.T) {
		cfg := PostgresConfig{Host: "localhost", User: "postgres", Password: "postgres", DBName: "app"}
		dsn, err := cfg.DatabaseURL()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		wantPrefix := "postgres://postgres:postgres@localhost:5432/app"
		if dsn[:len(wantPrefix)] != wantPrefix {
			t.Fatalf("dsn got %q, want prefix %q", dsn, wantPrefix)
		}
	})

	t.Run("escapes special characters", func(t *testing.T) {
		cfg := PostgresConfig{Host: "db.example", Port: "5432", User: "user@name", Password: "p@ss:word", DBName: "my db"}
		dsn, err := cfg.DatabaseURL()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		// net/url will escape user info and path.
		if dsn == "postgres://user@name:p@ss:word@db.example:5432/my db" {
			t.Fatalf("dsn not escaped: %q", dsn)
		}
	})

	t.Run("validates required fields", func(t *testing.T) {
		_, err := (PostgresConfig{}).DatabaseURL()
		if err == nil {
			t.Fatal("expected error")
		}
	})

}
