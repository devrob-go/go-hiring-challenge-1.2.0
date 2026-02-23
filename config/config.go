package config

import (
	"fmt"
	"net"
	neturl "net/url"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
	"gopkg.in/yaml.v3"
)

const DefaultConfigFile = "config/config.yaml"

type Config struct {
	App      AppConfig      `yaml:"app"`
	HTTP     HTTPConfig     `yaml:"http"`
	Database DatabaseConfig `yaml:"database"`
}

type AppConfig struct {
	Name    string `yaml:"name"`
	Version string `yaml:"version"`
	Env     string `yaml:"env"`
}

type HTTPConfig struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
}

type DatabaseConfig struct {
	Host          string `yaml:"host"`
	Port          int    `yaml:"port"`
	User          string `yaml:"user"`
	Password      string `yaml:"password"`
	Name          string `yaml:"name"`
	MigrationsDir string `yaml:"migrations_dir"`
}

func NewConfig() (*Config, error) {
	_ = godotenv.Load(".env")

	configPath := valueOrDefault("CONFIG_FILE", DefaultConfigFile)
	cfg := defaultConfig()

	if err := cfg.loadFromYAML(configPath); err != nil {
		return nil, err
	}

	cfg.applyEnvOverrides()

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func defaultConfig() *Config {
	return &Config{
		App: AppConfig{
			Name:    "go-hiring-challenge",
			Version: "0.1.0",
			Env:     "development",
		},
		HTTP: HTTPConfig{
			Host: "localhost",
			Port: 8080,
		},
		Database: DatabaseConfig{
			Host:          "localhost",
			Port:          5432,
			MigrationsDir: "migrations/postgresql",
		},
	}
}

func (c *Config) loadFromYAML(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open config file %q: %w", path, err)
	}
	defer func() {
		_ = file.Close()
	}()

	decoder := yaml.NewDecoder(file)
	decoder.KnownFields(true)

	if err := decoder.Decode(c); err != nil {
		return fmt.Errorf("decode config file %q: %w", path, err)
	}

	return nil
}

func (c *Config) applyEnvOverrides() {
	if value := strings.TrimSpace(os.Getenv("APP_NAME")); value != "" {
		c.App.Name = value
	}
	if value := strings.TrimSpace(os.Getenv("APP_VERSION")); value != "" {
		c.App.Version = value
	}
	if value := strings.TrimSpace(os.Getenv("APP_ENV")); value != "" {
		c.App.Env = value
	}

	if value := strings.TrimSpace(os.Getenv("HTTP_HOST")); value != "" {
		c.HTTP.Host = value
	}
	if value := strings.TrimSpace(os.Getenv("HTTP_PORT")); value != "" {
		c.HTTP.Port = parsePort(value)
	}

	if value := strings.TrimSpace(os.Getenv("POSTGRES_HOST")); value != "" {
		c.Database.Host = value
	}
	if value := strings.TrimSpace(os.Getenv("POSTGRES_PORT")); value != "" {
		c.Database.Port = parsePort(value)
	}
	if value := strings.TrimSpace(os.Getenv("POSTGRES_USER")); value != "" {
		c.Database.User = value
	}
	if value := strings.TrimSpace(os.Getenv("POSTGRES_PASSWORD")); value != "" {
		c.Database.Password = value
	}
	if value := strings.TrimSpace(os.Getenv("POSTGRES_DB")); value != "" {
		c.Database.Name = value
	}
	if value := strings.TrimSpace(os.Getenv("POSTGRES_MIGRATIONS_DIR")); value != "" {
		c.Database.MigrationsDir = value
	}
}

func (c *Config) Validate() error {
	required := map[string]string{
		"database.user":     c.Database.User,
		"database.password": c.Database.Password,
		"database.name":     c.Database.Name,
	}

	var missing []string
	for key, value := range required {
		if strings.TrimSpace(value) == "" {
			missing = append(missing, key)
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return fmt.Errorf("missing required config fields: %s", strings.Join(missing, ", "))
	}

	if c.HTTP.Port < 1 || c.HTTP.Port > 65535 {
		return fmt.Errorf("http.port must be between 1 and 65535")
	}
	if c.Database.Port < 1 || c.Database.Port > 65535 {
		return fmt.Errorf("database.port must be between 1 and 65535")
	}

	return nil
}

func (c *Config) DSN() string {
	u := &neturl.URL{
		Scheme: "postgres",
		User:   neturl.UserPassword(c.Database.User, c.Database.Password),
		Host:   net.JoinHostPort(c.Database.Host, strconv.Itoa(c.Database.Port)),
		Path:   "/" + c.Database.Name,
	}

	query := u.Query()
	query.Set("sslmode", "disable")
	u.RawQuery = query.Encode()

	return u.String()
}

func (c *Config) HTTPAddress() string {
	return fmt.Sprintf("%s:%d", c.HTTP.Host, c.HTTP.Port)
}

func valueOrDefault(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func parsePort(raw string) int {
	port, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return 0
	}
	return port
}
