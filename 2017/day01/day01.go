// Package day01 for Advent of Code 2017, day 1.
// https://adventofcode.com/2017/day/1
package day01

import (
	"bufio"
	"bytes"
	"fmt"
	"slices"
	"strings"
)

type Captcha struct {
	encoded string
}

func parseInput(input string) (Captcha, error) {
	buffer := bytes.NewBufferString(input)
	scanner := bufio.NewScanner(buffer)

	result := Captcha{}

	for scanner.Scan() {
		xLine := strings.Split(scanner.Text(), " ")
		xLine = slices.DeleteFunc(xLine, func(s string) bool { return s == "" })

		if len(xLine) != 1 {
			return Captcha{}, fmt.Errorf("malformed input")
		}

		result.encoded = xLine[0]
	}

	return result, nil
}
