package main

import (
	"os"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	// 控制台格式
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	log.Info().Str("user", "charlie").Int("id", 789).Msg("User login")
	log.Warn().Msg("This is a warning")
}
