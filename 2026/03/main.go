package main

import (
	"github.com/kmullin/advent-of-code/internal/cli"
	"github.com/rs/zerolog/log"
)

func part1(b []byte) (any, error) {
	log.Info().Str("b", string(b)).Int("len", len(b)).Msg("start")
	return 1, nil
}

func part2(b []byte) (any, error) {
	return 0, nil
}

func main() {
	cmd := cli.NewCmd(2026, 3, part1, part2)
	if err := cmd.Execute(); err != nil {
		log.Fatal().Err(err).Msg("")
	}
}
