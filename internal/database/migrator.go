package database

import (
	"database/sql"
	"fmt"
	"sync"

	"github.com/mytheresa/go-hiring-challenge/config"
	"github.com/pressly/goose/v3"
)

type Migrator struct {
	db            *sql.DB
	migrationsDir string
	dialect       string
}

var gooseMu sync.Mutex

func NewMigrator(db *Database, cfg *config.Config) (*Migrator, error) {
	sqlDB, err := db.DB.DB()
	if err != nil {
		return nil, fmt.Errorf("get *sql.DB: %w", err)
	}

	migrator := NewMigratorWithSQLDB(sqlDB, cfg.Database.MigrationsDir)
	if err := migrator.SetDialect("postgres"); err != nil {
		return nil, err
	}

	return migrator, nil
}

func NewMigratorWithSQLDB(sqlDB *sql.DB, migrationsDir string) *Migrator {
	return &Migrator{
		db:            sqlDB,
		migrationsDir: migrationsDir,
	}
}

func (m *Migrator) SetDialect(dialect string) error {
	gooseMu.Lock()
	defer gooseMu.Unlock()

	if err := goose.SetDialect(dialect); err != nil {
		return fmt.Errorf("set dialect: %w", err)
	}
	m.dialect = dialect
	return nil
}

func (m *Migrator) Up() error {
	return m.run("up", func() error {
		return goose.Up(m.db, m.migrationsDir)
	})
}

func (m *Migrator) Down() error {
	return m.run("down", func() error {
		return goose.Down(m.db, m.migrationsDir)
	})
}

func (m *Migrator) Reset() error {
	return m.run("reset", func() error {
		return goose.Reset(m.db, m.migrationsDir)
	})
}

func (m *Migrator) Fresh() error {
	if err := m.Reset(); err != nil {
		return fmt.Errorf("reset migrations: %w", err)
	}
	if err := m.Up(); err != nil {
		return fmt.Errorf("up migrations: %w", err)
	}
	return nil
}

func (m *Migrator) run(action string, fn func() error) error {
	gooseMu.Lock()
	defer gooseMu.Unlock()

	if m.dialect == "" {
		return fmt.Errorf("goose %s: dialect is not set", action)
	}
	if err := goose.SetDialect(m.dialect); err != nil {
		return fmt.Errorf("set dialect: %w", err)
	}
	if err := fn(); err != nil {
		return fmt.Errorf("goose %s: %w", action, err)
	}

	return nil
}
