package day02

import "strings"

func Part2(input string) (int, error) {
	tp, err := parseInput(input)
	if err != nil {
		return 0, err
	}

	tp.Maxx()

	return tp.Distance(), nil
}

func (tp *TravelProgram) Maxx() {
	sb := strings.Builder{}

	for _, r := range []rune{'r', 'v', 'b', 'g', 'y', 'o'} {
		count := strings.Count(string(*tp), string(r))
		sb.WriteString(strings.Repeat(string(r), count))
	}

	*tp = TravelProgram(sb.String())
}
