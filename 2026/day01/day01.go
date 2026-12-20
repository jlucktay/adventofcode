// Package day01 for Advent of Code 2026, day 1.
// https://adventofcode.com/2026/day/1
package day01

import (
	"bufio"
	"bytes"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
)

func parseInput(input string) (CrateIDs, error) {
	buffer := bytes.NewBufferString(input)
	scanner := bufio.NewScanner(buffer)

	result := make(CrateIDs, 0)

	for scanner.Scan() {
		xLine := strings.Split(scanner.Text(), " ")
		xLine = slices.DeleteFunc(xLine, func(s string) bool { return s == "" })

		if len(xLine) != 1 {
			return nil, fmt.Errorf("more than one field on parsed line '%s'", xLine)
		}

		parsedInt, err := strconv.Atoi(xLine[0])
		if err != nil {
			return nil, fmt.Errorf("could not parse integer from string '%s': %w", xLine[0], err)
		}

		result = append(result, parsedInt)
	}

	return result, nil
}

type CrateIDs []int

func (c *CrateIDs) ThreeCommonIDs(part2 bool) int {
	counts := make(map[int]int)

	for _, id := range *c {
		counts[id]++
	}

	keys := make([]int, 0)

	for key := range counts {
		keys = append(keys, key)
	}

	sort.SliceStable(keys, func(i, j int) bool {
		if part2 {
			return counts[keys[i]] < counts[keys[j]]
		} else {
			return counts[keys[i]] > counts[keys[j]]
		}
	})

	if len(keys) < 3 {
		return 0
	}

	return keys[0] * keys[1] * keys[2]
}
