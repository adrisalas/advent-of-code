package main

import (
	"testing"
)

var testWiring = []string{
	"jqt: rhn xhk nvd",
	"rsh: frs pzl lsr",
	"xhk: hfx",
	"cmg: qnr nvd lhk bvb",
	"rhn: xhk bvb hfx",
	"bvb: xhk hfx",
	"pzl: lsr hfx nvd",
	"qnr: nvd",
	"ntq: jqt hfx bvb xhk",
	"nvd: lhk",
	"lsr: lhk",
	"rzs: qnr cmg lsr rsh",
	"frs: qnr lhk lsr",
}

func Test_part1(t *testing.T) {
	want := 54

	got := part1(testWiring)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}

func Test_part2(t *testing.T) {
	want := 0

	got := part2()

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}
