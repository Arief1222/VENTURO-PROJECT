package logger

import (
	"os"

	"github.com/rs/zerolog"
)

var Log zerolog.Logger

func InitLogger() {
	// Configure zerolog for JSON output with timestamps
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	Log = zerolog.New(os.Stdout).With().Timestamp().Logger()

	// Set log level to Info by default
	zerolog.SetGlobalLevel(zerolog.InfoLevel)
}

func LogInfo(msg string) {
	Log.Info().Msg(msg)
}

func LogError(msg string) {
	Log.Error().Msg(msg)
}

func LogDebug(msg string) {
	Log.Debug().Msg(msg)
}

func LogWarn(msg string) {
	Log.Warn().Msg(msg)
}
