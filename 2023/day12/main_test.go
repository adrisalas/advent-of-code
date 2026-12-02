package main

import (
	"testing"
)

var testSprings = []string{
	"???.### 1,1,3",
	".??..??...?##. 1,1,3",
	"?#?#?#?#?#?#?#? 1,3,1,6",
	"????.#...#... 4,1,1",
	"????.######..#####. 1,6,5",
	"?###???????? 3,2,1",
}

func Test_part1(t *testing.T) {
	var want int64 = 21

	got := part1(testSprings)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}

func Test_part2(t *testing.T) {
	var want int64 = 525152

	got := part2(testSprings)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}
