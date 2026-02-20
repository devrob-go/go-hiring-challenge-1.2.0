package commands

import (
	"fmt"

	"github.com/mytheresa/go-hiring-challenge/config"
	"github.com/mytheresa/go-hiring-challenge/internal/database"
	"github.com/spf13/cobra"
)

var migrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "Manage database migrations",
}

var migrateUpCmd = &cobra.Command{
	Use:   "up",
	Short: "Apply all pending migrations",
	RunE: func(_ *cobra.Command, _ []string) error {
		return runWithMigrator(func(m *database.Migrator) error {
			return m.Up()
		})
	},
}

var migrateDownCmd = &cobra.Command{
	Use:   "down",
	Short: "Rollback one migration",
	RunE: func(_ *cobra.Command, _ []string) error {
		return runWithMigrator(func(m *database.Migrator) error {
			return m.Down()
		})
	},
}

var migrateCleanCmd = &cobra.Command{
	Use:   "clean",
	Short: "Rollback all applied migrations",
	RunE: func(_ *cobra.Command, _ []string) error {
		return runWithMigrator(func(m *database.Migrator) error {
			return m.Reset()
		})
	},
}

func init() {
	migrateCmd.AddCommand(migrateUpCmd)
	migrateCmd.AddCommand(migrateDownCmd)
	migrateCmd.AddCommand(migrateCleanCmd)
}

func runWithMigrator(run func(*database.Migrator) error) error {
	cfg, err := config.NewConfig()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	db, err := database.NewDatabase(cfg)
	if err != nil {
		return fmt.Errorf("connect database: %w", err)
	}

	sqlDB, err := db.DB.DB()
	if err != nil {
		return fmt.Errorf("get sql db: %w", err)
	}
	defer func() {
		_ = sqlDB.Close()
	}()

	migrator, err := database.NewMigrator(db, cfg)
	if err != nil {
		return fmt.Errorf("initialize migrator: %w", err)
	}

	return run(migrator)
}
