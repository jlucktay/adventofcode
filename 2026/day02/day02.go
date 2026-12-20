// Package day02 for Advent of Code 2026, day 2.
// https://adventofcode.com/2026/day/2
package day02

import (
	"bufio"
	"bytes"
	"slices"
	"strings"
)

func parseInput(input string) (TravelProgram, error) {
	buffer := bytes.NewBufferString(input)
	scanner := bufio.NewScanner(buffer)

	result := TravelProgram("")

	for scanner.Scan() {
		xLine := strings.Split(scanner.Text(), " ")
		xLine = slices.DeleteFunc(xLine, func(s string) bool { return s == "" })

		if len(xLine) < 1 {
			continue
		}

		result += TravelProgram(xLine[0])
	}

	return result, nil
}

type TravelProgram string

func (tp *TravelProgram) Distance() int {
	distances := map[rune]map[rune]int{
		'r': {'r': 6, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5},
		'o': {'r': 5, 'o': 6, 'y': 1, 'g': 2, 'b': 3, 'v': 4},
		'y': {'r': 4, 'o': 5, 'y': 6, 'g': 1, 'b': 2, 'v': 3},
		'g': {'r': 3, 'o': 4, 'y': 5, 'g': 6, 'b': 1, 'v': 2},
		'b': {'r': 2, 'o': 3, 'y': 4, 'g': 5, 'b': 6, 'v': 1},
		'v': {'r': 1, 'o': 2, 'y': 3, 'g': 4, 'b': 5, 'v': 6},
	}

	currentPosition := 'r'
	distance := 0

	for _, r := range *tp {
		distance += distances[currentPosition][r]
		currentPosition = r
	}

	return distance
}
