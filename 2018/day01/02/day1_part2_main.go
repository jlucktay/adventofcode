// Package main for Advent of Code 2018, day 1, part 2
// http://adventofcode.com/2018/day/1

// What is the first frequency your device reaches twice?

package main

import (
	"fmt"

	"go.jlucktay.dev/adventofcode/2018/day01"
)

func main() {
	fmt.Println(calibrateDevice(day01.ProcessInput(day01.GetInput())))
}
