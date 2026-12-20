/*
For example, using ^ to mark the robot's current position, suppose the robot had a program of obbvb:

    roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv
    ^ initial robot position

    roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv
     ^ robot travels distance 1 to next orange waypoint

    roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv
        ^ robot travels distance 3 to next blue waypoint

    roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv
              ^ robot travels distance 6 to next blue waypoint

    roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv
               ^ robot travels distance 1 to next violet waypoint

    roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv
                    ^ robot travels distance 5 to next blue waypoint

After these instructions, the robot has traveled a total distance of 16.

Here are a few more examples:

    A robot with program roygbv would travel a total distance of 11.
    A robot with program vbgyor would travel a total distance of 30.
    A robot with program vvvvvv would travel a total distance of 35.
*/

package day02_test

import (
	"testing"

	"github.com/matryer/is"

	"go.jlucktay.dev/adventofcode/2026/day02"
)

func TestPart1(t *testing.T) {
	is := is.New(t)

	testCases := map[string]struct {
		in   string
		want int
	}{
		"empty":       {"", 0},
		"for example": {"obbvb", 16},
		"extra 1":     {"roygbv", 11},
		"extra 2":     {"vbgyor", 30},
		"extra 3":     {"vvvvvv", 35},
	}

	for desc, testCase := range testCases {
		t.Run(desc, func(t *testing.T) {
			is := is.New(t)

			got, err := day02.Part1(testCase.in)
			is.NoErr(err)
			is.Equal(got, testCase.want)
		})
	}
}
