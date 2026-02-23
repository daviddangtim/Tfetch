package storage

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	"github.com/daviddangtim/tfetch/internal/config"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_"github.com/golang-migrate/migrate/v4/source/file"  // This one is correct
	"github.com/rs/zerolog/log"
)

func RunMigrations(cfg config.DatabaseConfig) error {
	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.Database,
		cfg.SSLMode,
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer db.Close()

	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		return fmt.Errorf("create driver: %w", err)
	}	

	wd, err := os.Getwd()
	if err != nil{
		return fmt.Errorf("get working directory: %w", err)
	}

	migrationsPath := filepath.Join(wd, "migrations")
	
	if _, err := os.Stat(migrationsPath); os.IsNotExist(err){
		return fmt.Errorf("migrations directory not found: %s", migrationsPath)
	}

	migrationsURL := fmt.Sprintf("file://%s", migrationsPath)

	log.Info().
		Str("path", migrationsPath).
		Str("url", migrationsURL).
		Msg("Loading migrations")

	m, err := migrate.NewWithDatabaseInstance(
		migrationsURL,
		cfg.Database,
		driver,
	)

	if err != nil{
		return fmt.Errorf("create migrate instance: %w", err)
	}

	version, dirty, err := m.Version()
	if err != nil{
		if err == migrate.ErrNilVersion || err.Error() == "no migration"{
			version = 0
			dirty = false
			log.Info().Msg("No migrations applied yet, starting fresh")
			} else {
				return fmt.Errorf("get version: %w", err)
		}

	}

	log.Info().
		Uint("version", version).
		Bool("dirty", dirty).
		Msg("Current migration version")

		if err := m.Up(); err != nil && err != migrate.ErrNoChange{
			return fmt.Errorf("run migrations: %w", err)
		}
	newVersion, _, err := m.Version()
	if err != nil{
		return fmt.Errorf("get new version: %w", err)
	}	

	log.Info().
		Uint("from", version).
		Uint("to", newVersion).
		Msg("Migrations applied successfully")
	return nil
}
