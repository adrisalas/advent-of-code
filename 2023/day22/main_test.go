package main

import (
	"testing"
)

var testBricks = []string{
	"1,0,1~1,2,1",
	"0,0,2~2,0,2",
	"0,2,3~2,2,3",
	"0,0,4~0,2,4",
	"2,0,5~2,2,5",
	"0,1,6~2,1,6",
	"1,1,8~1,1,9",
}

func Test_part1(t *testing.T) {
	want := 5

	got := part1(testBricks)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}

func Test_part2(t *testing.T) {
	want := 7

	got := part2(testBricks)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}
