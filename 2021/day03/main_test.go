package main

import (
	"testing"
)

var testDiagnostic = []string{
	"00100",
	"11110",
	"10110",
	"10111",
	"10101",
	"01111",
	"00111",
	"11100",
	"10000",
	"11001",
	"00010",
	"01010",
}

func Test_part1(t *testing.T) {
	want := 198

	got := part1(testDiagnostic)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}

func Test_part2(t *testing.T) {
	want := 230

	got := part2(testDiagnostic)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}
