package main

import (
	"testing"
)

var testInitializationSequence = "rn=1,cm-,qp=3,cm=2,qp-,pc=4,ot=9,ab=5,pc-,pc=6,ot=7"

func Test_part1(t *testing.T) {
	want := 1320

	got := part1(testInitializationSequence)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}

func Test_part2(t *testing.T) {
	want := 145

	got := part2(testInitializationSequence)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}
