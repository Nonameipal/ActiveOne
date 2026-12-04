package logger

import (
	"os"
	"time"

	"github.com/rs/zerolog"
)

var log zerolog.Logger

func init() {
	Configure(false)
}

func Configure(debug bool) {
	zerolog.TimeFieldFormat = time.RFC3339
	if debug {
		zerolog.SetGlobalLevel(zerolog.DebugLevel)
		log = zerolog.New(os.Stdout).
			With().
			Timestamp().
			Str("service", "auth-service").
			Caller().
			Logger()
		return
	}
	zerolog.SetGlobalLevel(zerolog.InfoLevel)
	log = zerolog.New(os.Stdout).
		With().
		Timestamp().
		Str("service", "auth-service").
		Logger()
}

func GetLogger() *zerolog.Logger {
	return &log
}
