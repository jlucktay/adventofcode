package day01

import "strconv"

func Part2(input string) (int, error) {
	c, err := parseInput(input)
	if err != nil {
		return 0, err
	}

	return c.DecodeHalfway(), nil
}

/*
DecodeHalfway looks halfway round.

Now, instead of considering the next digit, it wants you to consider the digit halfway around the circular list. That is, if your list contains 10 items, only include a digit in your sum if the digit 10/2 = 5 steps forward matches it. Fortunately, your list has an even number of elements.
*/
func (c *Captcha) DecodeHalfway() int {
	halfLength := len(c.encoded) / 2
	var sum int

	for i, r := range c.encoded {
		if i >= halfLength {
			sum *= 2
			break
		}

		current, _ := strconv.Atoi(string(r))
		halfwayForward := c.encoded[(i+halfLength)%len(c.encoded)]
		halfway, _ := strconv.Atoi(string(halfwayForward))

		if current == halfway {
			sum += current
		}
	}

	return sum
}
