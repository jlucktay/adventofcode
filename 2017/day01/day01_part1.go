package day01

import "strconv"

func Part1(input string) (int, error) {
	c, err := parseInput(input)
	if err != nil {
		return 0, err
	}

	return c.Decode(), nil
}

/*
Decode the captcha.

The captcha requires you to review a sequence of digits (your puzzle input) and find the sum of all digits that match the next digit in the list. The list is circular, so the digit after the last digit is the first digit in the list.
*/
func (c *Captcha) Decode() int {
	var current, previous, sum int

	if len(c.encoded) == 0 {
		return sum
	}

	for _, r := range c.encoded {
		previous = current
		current, _ = strconv.Atoi(string(r))

		if previous == current {
			sum += current
		}
	}

	if c.encoded[0] == c.encoded[len(c.encoded)-1] {
		finalMatch, _ := strconv.Atoi(string(c.encoded[0]))
		sum += finalMatch
	}

	return sum
}
