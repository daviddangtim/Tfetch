package logger

import (
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

type Logger struct{
	logger zerolog.Logger
}

type Config struct {
	Level string
}