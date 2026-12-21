// Package main for Advent of Code 2017, day 4, part 1
// http://adventofcode.com/2017/day/4
package main

import (
	"slices"
	"strings"
)

func validatePassphrase(passphrase string) bool {
	if len(passphrase) == 0 {
		return false
	}

	split := strings.Split(passphrase, " ")

	for a, b := range split {
		if slices.Contains(split[a+1:], b) {
			return false
		}
	}

	return true
}
