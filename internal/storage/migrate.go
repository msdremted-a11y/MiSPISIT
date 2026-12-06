package storage

import (
	"database/sql"
	"embed"
	"errors"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

func runMigrations(db *sql.DB) error {
	var tables int
	if err := db.QueryRow(`SELECT count(*) FROM information_schema.tables
		WHERE table_schema = current_schema()
		AND table_name IN ('snapshot', 'rejection', 'notification')`).Scan(&tables); err != nil {
		return fmt.Errorf("проверка структуры базы: %w", err)
	}
	var hasHistory bool
	if err := db.QueryRow(`SELECT EXISTS (SELECT 1 FROM information_schema.tables
		WHERE table_schema = current_schema() AND table_name = 'schema_migrations')`).Scan(&hasHistory); err != nil {
		return fmt.Errorf("проверка журнала миграций: %w", err)
	}

	source, err := iofs.New(migrationFiles, "migrations")
	if err != nil {
		return err
	}
	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		return err
	}
	m, err := migrate.NewWithInstance("iofs", source, "postgres", driver)
	if err != nil {
		return err
	}

	if !hasHistory {
		switch tables {
		case 0:
		case 3:
			if err := m.Force(1); err != nil {
				return fmt.Errorf("отметка структуры версии 0.0.5: %w", err)
			}
		default:
			return fmt.Errorf("частичная структура базы без журнала миграций: найдено таблиц %d из 3", tables)
		}
	}
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("применение миграций: %w", err)
	}
	return nil
}
