package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

type Config struct {
	App      AppConfig      `mapstructure:"app"`
	Database DatabaseConfig `mapstructture:"database"`
	Download DownloadConfig `mapstructure:"download"`
	Storage  StorageConfig  `mapstructure:"storage"`
}

type AppConfig struct {
	Name    string `mapstructure:"name"`
	Version string `mapstructure:"version"`
}

type DatabaseConfig struct {
	Host          string `mapstructue:"host"`
	Port          int    `mapstructute:"port"`
	User          string `mapstructute:"user"`
	Password      string `mapstructute:"password"`
	Database      string `mapstructute:"database"`
	SSLMode       string `mapstructute:"sslmode"`
	MaxConns      int    `mapstructute:"maxconns"`
	MinConns      int    `mapstructute:"minconns"`
	MigrationsDir string `mapstructure:"migrations_dir"`
}

type DownloadConfig struct {
	Concurrent    int   `mapstructute:"concurrent"`
	ChunksPerFile int   `mapstructute:"chunks_per_file"`
	ChunkSize     int64 `mapstructute:"chunk_size"`
	Timeout       int   `mapstructute:"timeout"`
}

type StorageConfig struct {
	DownloadDir string `mapstructute:"download_dir"`
	TempDir     string `mapstructute:"temp_dir"`
}

func Load(configPath string) (*Config, error) {
	if configPath == "" {
		configPath = "configs/config.yaml"
	}

	viper.SetConfigFile(configPath)
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}
	cfg.Storage.DownloadDir = expandPath(cfg.Storage.DownloadDir)
	cfg.Storage.TempDir = expandPath(cfg.Storage.TempDir)

	return &cfg, nil
}

func expandPath(path string) string {
	if len(path) > 0 && path[0] == '~' {
		home, _ := os.UserHomeDir()
		return filepath.Join(home, path[1:])
	}
	return path
}
