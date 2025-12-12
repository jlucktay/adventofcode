// Package day10 for Advent of Code 2025, day 10.
// https://adventofcode.com/2025/day/10
package day10

import (
	"bufio"
	"bytes"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"strings"
)

type Factory struct {
	lights  []light
	buttons []button
	joltage [][]int
}

type light struct {
	currentState []bool
	targetState  []bool
}

// button only needs to be pressed at most once.
type button []int

func parseInput(input string) (Factory, error) {
	buffer := bytes.NewBufferString(input)
	scanner := bufio.NewScanner(buffer)

	result := Factory{
		lights:  make([]light, 0),
		buttons: make([]button, 0),
		joltage: make([][]int, 0),
	}

	for scanner.Scan() {
		xLine := strings.Split(scanner.Text(), " ")
		xLine = slices.DeleteFunc(xLine, func(s string) bool { return s == "" })

		for xlIdx, raw := range xLine {
			if xlIdx == 0 {
				if raw[0:1] != "[" {
					return Factory{}, fmt.Errorf("light '%s' should start with '['", raw)
				}

				slog.Debug("light", slog.String("raw", raw))

				raw = strings.Trim(raw, "[]")

				newLight := light{
					targetState: make([]bool, 0),
				}

				for _, r := range raw {
					switch r {
					case '.':
						newLight.targetState = append(newLight.targetState, false)
					case '#':
						newLight.targetState = append(newLight.targetState, true)
					default:
						return Factory{}, fmt.Errorf("light '%s' should be '.' or '#'", string(r))
					}
				}

				newLight.currentState = make([]bool, len(newLight.targetState))
				for idx := range newLight.targetState {
					newLight.currentState[idx] = false
				}

				result.lights = append(result.lights, newLight)
			} else if xlIdx == len(xLine)-1 {
				if raw[0:1] != "{" {
					return Factory{}, fmt.Errorf("joltage '%s' should start with '{'", raw)
				}

				slog.Debug("joltage", slog.String("raw", raw))

				raw = strings.Trim(raw, "{}")

				newJoltage := make([]int, 0)

				for _, rawJolt := range strings.Split(raw, ",") {
					jolt, err := strconv.Atoi(rawJolt)
					if err != nil {
						return Factory{}, fmt.Errorf("converting joltage '%s': %w", rawJolt, err)
					}

					newJoltage = append(newJoltage, jolt)
				}

				result.joltage = append(result.joltage, newJoltage)
			} else {
				if raw[0:1] != "(" {
					return Factory{}, fmt.Errorf("button '%s' should start with '('", raw)
				}

				slog.Debug("button", slog.String("raw", raw))

				raw = strings.Trim(raw, "()")

				newButton := make(button, 0)

				for _, rawButton := range strings.Split(raw, ",") {
					button, err := strconv.Atoi(rawButton)
					if err != nil {
						return Factory{}, fmt.Errorf("converting button '%s': %w", rawButton, err)
					}

					newButton = append(newButton, button)
				}

				result.buttons = append(result.buttons, newButton)
			}
		}
	}

	return result, nil
}
