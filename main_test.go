package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name  string
		input int
		want  int
	}{
		{"Negative size", -1, 0},
		{"Zero size", 0, 0},
		{"Positive size", 10, 10},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			res := generateRandomElements(test.input)
			assert.Len(t, res, test.want)
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name  string
		input []int
		want  int
	}{
		{"Empty array", []int{}, 0},
		{"Single element array", []int{4}, 4},
		{"Several elements array", []int{2, -5, 14, 3, 74, 9}, 74},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			res := maximum(test.input)
			assert.Equal(t, res, test.want)
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name  string
		input []int
		want  int
	}{
		{"Empty array", []int{}, 0},
		{"Single element array", []int{4}, 4},
		{"6 elements array", []int{2, -5, 14, 3, 74, 9}, 74},
		{"8 elements array", []int{2, -5, 14, 3, 74, 9, 43, 100}, 100},
		{"17 elements array", []int{2, -5, 14, 3, 74, 9, 43, 100, 34, 22, 13, 89, 93, 95, 1, -234, 234}, 234},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			res := maxChunks(test.input)
			assert.Equal(t, res, test.want)
		})
	}
}
