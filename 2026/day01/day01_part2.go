package day01

func Part2(input string) (int, error) {
	cIDs, err := parseInput(input)
	if err != nil {
		return 0, err
	}

	return cIDs.ThreeCommonIDs(true), nil
}
