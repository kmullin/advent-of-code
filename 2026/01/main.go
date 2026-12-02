package main

import (
	"bufio"
	"bytes"
	"fmt"
	"strconv"

	"github.com/kmullin/advent-of-code/internal/cli"
	"github.com/rs/zerolog/log"
)

// part1 finds the top 3 occurrances of a number and multiplies them together
func part1(b []byte) (any, error) {
	counter := make(map[int]int, 0)
	scanner := bufio.NewScanner(bytes.NewReader(b))

	var maxOccurrances int
	// count occurrances
	for scanner.Scan() {
		s := scanner.Text()
		i, err := strconv.Atoi(s)
		if err != nil {
			return "", fmt.Errorf("err converting to int: %w", err)
		}

		counter[i]++
		if counter[i] > maxOccurrances {
			maxOccurrances = counter[i]
		}
	}
	log.Debug().Int("maxOccurrances", maxOccurrances).Msg("")

	var mostCommon []int
	var nextLower int
	for len(mostCommon) < 3 {
		for i, count := range counter {
			if count == maxOccurrances-nextLower {
				mostCommon = append(mostCommon, i)
			}
		}
		nextLower++
	}
	log.Debug().Ints("mostCommon", mostCommon).Msg("")

	multiplied := mostCommon[0]
	for _, num := range mostCommon[1:] {
		multiplied *= num
	}

	return multiplied, nil
}

// part2 finds the bottom 3 occurrances of a number and multiplies them together
func part2(b []byte) (any, error) {
	counter := make(map[int]int, 0)
	scanner := bufio.NewScanner(bytes.NewReader(b))

	var minOccurrances int
	// count occurrances
	for scanner.Scan() {
		s := scanner.Text()
		i, err := strconv.Atoi(s)
		if err != nil {
			return "", fmt.Errorf("err converting to int: %w", err)
		}

		counter[i]++
		if minOccurrances == 0 || counter[i] < minOccurrances {
			minOccurrances = counter[i]
		}
	}
	log.Debug().Int("minOccurrances", minOccurrances).Msg("")

	var leastCommon []int
	var nextHigher int
	for len(leastCommon) < 3 {
		for i, count := range counter {
			if count == minOccurrances+nextHigher {
				leastCommon = append(leastCommon, i)
			}
		}
		nextHigher++
	}
	log.Debug().Ints("leastCommon", leastCommon).Msg("")

	multiplied := leastCommon[0]
	for _, num := range leastCommon[1:] {
		multiplied *= num
	}

	return multiplied, nil
}

func main() {
	cmd := cli.NewCmd(2026, 1, part1, part2)
	if err := cmd.Execute(); err != nil {
		log.Fatal().Err(err).Msg("")
	}
}
