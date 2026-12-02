package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

var exampleText = []byte(`57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`)

func TestPart1(t *testing.T) {
	c, err := part1(exampleText)
	assert.NoError(t, err)
	assert.Equal(t, 186276, c)
}

func TestPart2(t *testing.T) {
	c, err := part2(exampleText)
	assert.NoError(t, err)
	assert.Equal(t, 193050, c)
}
