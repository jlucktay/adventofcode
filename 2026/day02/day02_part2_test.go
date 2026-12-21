/*
For example, suppose the robot had an initial program of rybryb:

- The robot starts at a red waypoint.
- The first instruction in the rearranged program could be r (distance 6), y (distance 2), or b (distance 4), so the first instruction should be r.
- The next instruction could again be r (distance 6), y (distance 2), or b (distance 4), so the next instruction should be r.
- Next, there are no more r instructions left to use; the options are y (distance 2) or b (distance 4). So, the next instruction should be b.
- Now, the options are b (distance 6) or y (distance 4), so the next instruction should again be b.
- Finally, the only instructions left are all y, so the last two instructions will both be y (distance 4, then distance 6).

So, the program rybryb could be rearranged into rrbbyy, giving a total distance of 32.
*/

package day02_test

import (
	"testing"

	"github.com/matryer/is"

	"go.jlucktay.dev/adventofcode/2026/day02"
)

func TestPart2(t *testing.T) {
	is := is.New(t)

	testCases := map[string]struct {
		in   string
		want int
	}{
		"empty":       {"", 0},
		"for example": {"rybryb", 32},
		"extra 1":     {"vrvbvg", 33},
		"extra 2":     {"groovyyoyo", 55},
		"extra 3":     {"roygbvroygbvroygbv", 103},
	}

	for desc, testCase := range testCases {
		t.Run(desc, func(t *testing.T) {
			is := is.New(t)

			got, err := day02.Part2(testCase.in)
			is.NoErr(err)
			is.Equal(got, testCase.want)
		})
	}
}
