package main

import (
	"flag"
	"os"

	"github.com/daviddangtim/tfetch/internal/config"
	"github.com/daviddangtim/tfetch/internal/storage"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main()  {
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stdout})

	configPath := flag.String("config", "configs/config.yaml", "config file path")
	runMigrations := flag.Bool("migrate", false, "run database migrations")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil{
		log.Fatal().Err(err).Msg("Failed to load config")
	}

	log.Info().
		Str("name", cfg.App.Name).
		Str("version", cfg.App.Version).
		Str("config_file", *configPath).
		Msg("Starting application")
	

	if *runMigrations {
		log.Info().Msg("Running database migrations")
		if err := storage.RunMigrations(cfg.Database); err != nil{
			log.Fatal().Err(err).Msg("Migration failed")
		}
		log.Info().Msg("Migrations completed")
		return
	}
	
	db, err := storage.NewDatabase(cfg.Database)
	if err != nil{
		log.Fatal().Err(err).Msg("Failed to connect to database")
	}
	defer db.Close()

	log.Info().Msg("Application initialized successfully")

}
