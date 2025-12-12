// Package day10 for Advent of Code 2025, day 10, part 1.
// https://adventofcode.com/2025/day/10
package day10

import "log/slog"

func Part1(input string) (int, error) {
	f, err := parseInput(input)
	if err != nil {
		return 0, err
	}

	result := 0

	slog.Debug("factory", slog.Any("raw", f))

	return result, nil
}
