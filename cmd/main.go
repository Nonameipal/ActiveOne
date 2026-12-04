package main

import (
	"os"

	"ActiveOne/internal/app"
	"ActiveOne/internal/logger"
)

func main() {
	log := logger.GetLogger()

	if err := app.Run(); err != nil {
		log.Error().Err(err).Msg("application stopped")
		os.Exit(1)
	}
}
