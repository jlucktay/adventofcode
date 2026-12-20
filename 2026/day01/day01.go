// Package day01 for Advent of Code 2026, day 1.
// https://adventofcode.com/2026/day/1
package day01

import (
	"bufio"
	"bytes"
	"slices"
	"strings"
)

func parseInput(input string) (struct{}, error) {
	buffer := bytes.NewBufferString(input)
	scanner := bufio.NewScanner(buffer)

	result := struct{}{}

	for scanner.Scan() {
		xLine := strings.Split(scanner.Text(), " ")
		xLine = slices.DeleteFunc(xLine, func(s string) bool { return s == "" })

		// ...
		// go through input line by line and roll up into result
		// ...

		_ = xLine
	}

	// ...
	// validate parsed result
	// ...

	return result, nil
}
