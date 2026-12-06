package main

import (
	"bytes"

	"github.com/kmullin/advent-of-code/internal/cli"
	"github.com/kmullin/advent-of-code/internal/common"
	"github.com/rs/zerolog/log"
)

func part1(b []byte) (any, error) {
	b = bytes.TrimSpace(b)
	grid, err := common.NewGrid(b)
	if err != nil {
		return 0, err
	}
	edges := grid.Edges(common.Coord{X: 2, Y: 3}, false)
	log.Info().Interface("edges", edges).Msg("")
	return 0, nil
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
