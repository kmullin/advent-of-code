package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPart1(t *testing.T) {
	examplePrograms := []struct {
		program          []byte
		expectedDistance int
	}{
		{[]byte(`obbvb`), 16},
		{[]byte(`roygbv`), 11},
		{[]byte(`vbgyor`), 30},
		{[]byte(`vvvvvv`), 35},
	}

	for _, p := range examplePrograms {
		t.Run(string(p.program), func(t *testing.T) {
			distance, err := part1(p.program)
			assert.NoError(t, err)
			assert.Equal(t, p.expectedDistance, distance)
		})
	}
}

func TestPart2(t *testing.T) {
	examplePrograms := []struct {
		program          []byte
		expectedDistance int
	}{
		{[]byte(`rybryb`), 32},
		{[]byte(`vrvbvg`), 33},
		{[]byte(`groovyyoyo`), 55},
		{[]byte(`roygbvroygbvroygbv`), 103},
	}

	for _, p := range examplePrograms {
		t.Run(string(p.program), func(t *testing.T) {
			distance, err := part2(p.program)
			assert.NoError(t, err)
			assert.Equal(t, p.expectedDistance, distance)
		})
	}
}
