package config

import (
	"os"
	"testing"
)

func TestDatabaseURL_FromPostgresEnv(t *testing.T) {
	t.Setenv("POSTGRES_HOST", "db.example")
	t.Setenv("POSTGRES_USER", "maths")
	t.Setenv("POSTGRES_PASSWORD", "4RwFtbW0+g0i0KL2ZofKxqYltgeJDyv")
	t.Setenv("POSTGRES_DB", "maths_lms")
	os.Unsetenv("DATABASE_URL")

	got := databaseURL()
	want := ExampleConnString("db.example", "maths", "4RwFtbW0+g0i0KL2ZofKxqYltgeJDyv", "maths_lms")
	if got != want {
		t.Fatalf("databaseURL() = %q, want %q", got, want)
	}
}

func TestDatabaseURL_Fallback(t *testing.T) {
	os.Unsetenv("POSTGRES_HOST")
	t.Setenv("DATABASE_URL", "postgres://u:p@localhost:5432/db?sslmode=disable")
	if got := databaseURL(); got != "postgres://u:p@localhost:5432/db?sslmode=disable" {
		t.Fatalf("unexpected fallback: %q", got)
	}
}
