package main

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPart1(t *testing.T) {
	exampleGrid := []struct {
		grid            []byte
		expectedSquares int
	}{
		// contain 1 square
		{
			grid:            []byte("#...#\n.....\n.....\n.....\n#...#"), // does not have newline at the end
			expectedSquares: 1,
		},
		{
			grid:            []byte(".#..#\n.....\n.....\n.#..#\n....."), // does not have newline at the end
			expectedSquares: 1,
		},
		{
			grid:            []byte(".....\n.....\n.##..\n.##..\n....."), // does not have newline at the end
			expectedSquares: 1,
		},
		{
			grid:            []byte("#.###\n.##.#\n##.##\n.#.#.\n.##.#"), // does not have newline at the end
			expectedSquares: 1,
		},

		// contain 2 squares
		{
			grid:            []byte("#..#\n.##.\n.##.\n#..#"), // does not have newline at the end
			expectedSquares: 2,
		},
		{
			grid:            []byte("#...#\n.....\n..#.#\n.....\n#.#.#"), // does not have newline at the end
			expectedSquares: 2,
		},
		{
			grid:            []byte("#...#..\n.......\n..#...#\n#...#..\n.......\n..#...#"), // does not have newline at the end
			expectedSquares: 2,
		},
		{
			grid:            []byte(".##..\n.##.#\n.....\n#.##.\n..##."), // does not have newline at the end
			expectedSquares: 2,
		},

		// contains 5 squares
		{
			grid:            []byte("#.#.#\n.....\n#.#.#\n.....\n#####"), // does not have newline at the end
			expectedSquares: 5,
		},

		// contains 30 squares
		{
			grid:            []byte("#####\n#####\n#####\n#####\n#####"), // does not have newline at the end
			expectedSquares: 30,
		},
	}

	for i, g := range exampleGrid {
		t.Run(fmt.Sprintf("example%v", i+1), func(t *testing.T) {
			res, err := part1(g.grid)
			assert.NoError(t, err)
			assert.Equal(t, g.expectedSquares, res)
		})
	}
}

func TestPart2(t *testing.T) {
}
