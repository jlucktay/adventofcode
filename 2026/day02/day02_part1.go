package day02

func Part1(input string) (int, error) {
	tp, err := parseInput(input)
	if err != nil {
		return 0, err
	}

	return tp.Distance(), nil
}
