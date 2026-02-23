package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidate(t *testing.T) {
	cfg := Config{
		HTTP: HTTPConfig{Host: "localhost", Port: 8080},
		Database: DatabaseConfig{
			Host:          "localhost",
			Port:          5432,
			User:          "postgres",
			Password:      "postgres",
			Name:          "challenge",
			MigrationsDir: "migrations/postgresql",
		},
	}

	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected valid config, got error: %v", err)
	}

	cfg.HTTP.Port = 0
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected HTTP port validation error")
	}

	cfg.HTTP.Port = 8080
	cfg.Database.User = ""
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected missing required field validation error")
	}
}

func TestDSNAndHTTPAddress(t *testing.T) {
	cfg := Config{
		HTTP: HTTPConfig{Host: "127.0.0.1", Port: 8081},
		Database: DatabaseConfig{
			Host:          "db",
			Port:          5432,
			User:          "user",
			Password:      "pass",
			Name:          "name",
			MigrationsDir: "migrations/postgresql",
		},
	}

	if got := cfg.HTTPAddress(); got != "127.0.0.1:8081" {
		t.Fatalf("unexpected HTTP address: %s", got)
	}

	expectedDSN := "postgres://user:pass@db:5432/name?sslmode=disable"
	if got := cfg.DSN(); got != expectedDSN {
		t.Fatalf("unexpected DSN: %s", got)
	}

	cfg.Database.Password = "pa:ss@word"
	expectedEscapedDSN := "postgres://user:pa%3Ass%40word@db:5432/name?sslmode=disable"
	if got := cfg.DSN(); got != expectedEscapedDSN {
		t.Fatalf("expected escaped DSN, got: %s", got)
	}
}

func TestNewConfig_LoadsFromYAML(t *testing.T) {
	clearConfigEnv(t)

	configPath := writeTempConfig(t, `
app:
  name: my-api
  version: 1.2.3
  env: test
http:
  host: 127.0.0.1
  port: 8090
database:
  host: db-host
  port: 5433
  user: db-user
  password: db-pass
  name: db-name
  migrations_dir: ./db/migrations
`)
	t.Setenv("CONFIG_FILE", configPath)

	cfg, err := NewConfig()
	if err != nil {
		t.Fatalf("expected config to load, got error: %v", err)
	}

	if cfg.App.Name != "my-api" || cfg.App.Version != "1.2.3" || cfg.App.Env != "test" {
		t.Fatalf("unexpected app config: %+v", cfg.App)
	}
	if cfg.HTTP.Host != "127.0.0.1" || cfg.HTTP.Port != 8090 {
		t.Fatalf("unexpected http config: %+v", cfg.HTTP)
	}
	if cfg.Database.Host != "db-host" || cfg.Database.Port != 5433 ||
		cfg.Database.User != "db-user" || cfg.Database.Password != "db-pass" ||
		cfg.Database.Name != "db-name" || cfg.Database.MigrationsDir != "./db/migrations" {
		t.Fatalf("unexpected database config: %+v", cfg.Database)
	}
}

func TestNewConfig_EnvOverridesYAML(t *testing.T) {
	clearConfigEnv(t)

	configPath := writeTempConfig(t, `
app:
  name: my-api
  version: 1.2.3
  env: test
http:
  host: 127.0.0.1
  port: 8090
database:
  host: db-host
  port: 5433
  user: db-user
  password: db-pass
  name: db-name
  migrations_dir: ./db/migrations
`)
	t.Setenv("CONFIG_FILE", configPath)
	t.Setenv("APP_ENV", "production")
	t.Setenv("HTTP_HOST", "0.0.0.0")
	t.Setenv("HTTP_PORT", "9000")
	t.Setenv("POSTGRES_HOST", "postgres")
	t.Setenv("POSTGRES_PORT", "5432")
	t.Setenv("POSTGRES_USER", "postgres")
	t.Setenv("POSTGRES_PASSWORD", "password")
	t.Setenv("POSTGRES_DB", "challenge")
	t.Setenv("POSTGRES_MIGRATIONS_DIR", "/app/migrations/postgresql")

	cfg, err := NewConfig()
	if err != nil {
		t.Fatalf("expected config to load, got error: %v", err)
	}

	if cfg.App.Env != "production" {
		t.Fatalf("expected env override for app.env, got %s", cfg.App.Env)
	}
	if cfg.HTTP.Host != "0.0.0.0" || cfg.HTTP.Port != 9000 {
		t.Fatalf("unexpected http overrides: %+v", cfg.HTTP)
	}
	if cfg.Database.Host != "postgres" ||
		cfg.Database.Port != 5432 ||
		cfg.Database.User != "postgres" ||
		cfg.Database.Password != "password" ||
		cfg.Database.Name != "challenge" ||
		cfg.Database.MigrationsDir != "/app/migrations/postgresql" {
		t.Fatalf("unexpected database overrides: %+v", cfg.Database)
	}
}

func TestNewConfig_UsesDefaultMigrationsDirWhenMissing(t *testing.T) {
	clearConfigEnv(t)

	configPath := writeTempConfig(t, `
database:
  user: postgres
  password: password
  name: challenge
`)
	t.Setenv("CONFIG_FILE", configPath)

	cfg, err := NewConfig()
	if err != nil {
		t.Fatalf("expected config to load, got error: %v", err)
	}

	if cfg.Database.MigrationsDir != "migrations/postgresql" {
		t.Fatalf("expected default migrations dir, got: %s", cfg.Database.MigrationsDir)
	}
}

func TestNewConfig_FailsWhenConfigFileMissing(t *testing.T) {
	clearConfigEnv(t)
	t.Setenv("CONFIG_FILE", filepath.Join(t.TempDir(), "missing.yaml"))

	_, err := NewConfig()
	if err == nil {
		t.Fatal("expected error for missing config file")
	}
}

func clearConfigEnv(t *testing.T) {
	t.Helper()

	keys := []string{
		"APP_NAME",
		"APP_VERSION",
		"APP_ENV",
		"HTTP_HOST",
		"HTTP_PORT",
		"POSTGRES_HOST",
		"POSTGRES_PORT",
		"POSTGRES_USER",
		"POSTGRES_PASSWORD",
		"POSTGRES_DB",
		"POSTGRES_MIGRATIONS_DIR",
	}

	for _, key := range keys {
		t.Setenv(key, "")
	}
}

func writeTempConfig(t *testing.T, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("failed to write temp config file: %v", err)
	}

	return path
}
