package main

import (
	"bytes"
	"slices"
	"strings"

	"github.com/kmullin/advent-of-code/internal/cli"
	"github.com/rs/zerolog/log"
)

type Waypoints struct {
	pattern string
	pos     int
}

const WaypointPattern = "roygbv"

func (wp *Waypoints) DistanceTo(s string) int {
	wrapped := wp.pos % len(wp.pattern)

	log.Debug().
		Str("next", s).
		Int("pos", wp.pos).
		Int("wrapped", wrapped).
		Str("current", string(wp.pattern[wrapped])).
		Msg("start")

	return strings.Index(wp.pattern[wrapped+1:]+wp.pattern, s) + 1
}

// MoveTo returns the distance given to chain
func (wp *Waypoints) MoveTo(i int) int {
	wp.pos += i
	log.Debug().
		Int("distance", i).
		Int("pos", wp.pos).
		Msg("moved")
	return i
}

func (wp *Waypoints) TotalDistance(program string) int {
	var distance int
	for _, p := range program {
		distance += wp.MoveTo(wp.DistanceTo(string(p)))
	}
	return distance
}

func part1(b []byte) (any, error) {
	var waypoints = &Waypoints{pattern: WaypointPattern}

	s := string(bytes.TrimSpace(b))
	log.Info().Str("program", s).Msg("start")

	return waypoints.TotalDistance(s), nil
}

func part2(b []byte) (any, error) {
	var waypoints = &Waypoints{pattern: WaypointPattern}

	s := string(bytes.TrimSpace(b))
	log.Info().Str("program", s).Msg("start")

	// MAXIMUM distance, would be sorted by furthest distance, which is basically just
	// sorting all the previous waypoints by the one previously, after itself

	// rank each by distance, based on starting a 'r'
	rank := make(map[rune]int, len(waypoints.pattern))
	for _, r := range waypoints.pattern {
		rank[r] = waypoints.DistanceTo(string(r))
	}

	runeSlice := []rune(s)
	slices.SortFunc(runeSlice, func(i, j rune) int {
		switch {
		case rank[i] < rank[j]:
			return 1
		case rank[i] > rank[j]:
			return -1
		default:
			return 0
		}
	})

	log.Debug().Interface("rank", rank).Str("s", string(runeSlice)).Msg("")

	return waypoints.TotalDistance(string(runeSlice)), nil
}

func main() {
	cmd := cli.NewCmd(2026, 2, part1, part2)
	if err := cmd.Execute(); err != nil {
		log.Fatal().Err(err).Msg("")
	}
}
