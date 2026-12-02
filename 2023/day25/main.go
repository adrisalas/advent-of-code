package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/adrisalas/advent-of-code/utils"
)

type link struct {
	from int
	to   int
}

type flowEdge struct {
	to       int
	reverse  int
	capacity int
}

type dinic struct {
	graph [][]flowEdge
	level []int
	iter  []int
}

func newDinic(size int) *dinic {
	return &dinic{
		graph: make([][]flowEdge, size),
		level: make([]int, size),
		iter:  make([]int, size),
	}
}

func (d *dinic) addEdge(from int, to int, capacity int) {
	d.graph[from] = append(d.graph[from], flowEdge{to: to, reverse: len(d.graph[to]), capacity: capacity})
	d.graph[to] = append(d.graph[to], flowEdge{to: from, reverse: len(d.graph[from]) - 1, capacity: 0})
}

func (d *dinic) bfs(source int, sink int) bool {
	for i := range d.level {
		d.level[i] = -1
	}
	d.level[source] = 0

	queue := []int{source}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		for _, edge := range d.graph[current] {
			if edge.capacity > 0 && d.level[edge.to] < 0 {
				d.level[edge.to] = d.level[current] + 1
				queue = append(queue, edge.to)
			}
		}
	}

	return d.level[sink] >= 0
}

func (d *dinic) dfs(current int, sink int, flow int) int {
	if current == sink {
		return flow
	}

	for ; d.iter[current] < len(d.graph[current]); d.iter[current]++ {
		edge := &d.graph[current][d.iter[current]]
		if edge.capacity <= 0 || d.level[current]+1 != d.level[edge.to] {
			continue
		}

		pushed := d.dfs(edge.to, sink, min(flow, edge.capacity))
		if pushed > 0 {
			edge.capacity -= pushed
			d.graph[edge.to][edge.reverse].capacity += pushed
			return pushed
		}
	}

	return 0
}

func (d *dinic) maxFlow(source int, sink int) int {
	flow := 0
	for d.bfs(source, sink) {
		for i := range d.iter {
			d.iter[i] = 0
		}
		for {
			pushed := d.dfs(source, sink, 1<<30)
			if pushed == 0 {
				break
			}
			flow += pushed
		}
	}
	return flow
}

func (d *dinic) reachableFrom(source int) []bool {
	reachable := make([]bool, len(d.graph))
	reachable[source] = true

	queue := []int{source}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		for _, edge := range d.graph[current] {
			if edge.capacity > 0 && !reachable[edge.to] {
				reachable[edge.to] = true
				queue = append(queue, edge.to)
			}
		}
	}
	return reachable
}

func main() {
	input := utils.ReadFileToStringSlice(2023, "day25.txt")

	start := time.Now()
	fmt.Printf("Part1: %d\n", part1(input))
	utils.PrintTimeTook(start)
	fmt.Printf("Part2: %d\n", part2())
	utils.PrintTimeTook(start)
}

func part1(input []string) int {
	links, size := parseLinks(input)
	source := 0

	for sink := 1; sink < size; sink++ {
		network := newDinic(size)
		for _, current := range links {
			network.addEdge(current.from, current.to, 1)
			network.addEdge(current.to, current.from, 1)
		}

		if network.maxFlow(source, sink) != 3 {
			continue
		}

		reachable := network.reachableFrom(source)
		left := 0
		for _, isReachable := range reachable {
			if isReachable {
				left++
			}
		}
		return left * (size - left)
	}

	panic("No minimum cut of size 3 found")
}

// Day 25 has no second puzzle.
func part2() int {
	return 0
}

func parseLinks(input []string) ([]link, int) {
	ids := make(map[string]int)
	getID := func(name string) int {
		if id, ok := ids[name]; ok {
			return id
		}
		id := len(ids)
		ids[name] = id
		return id
	}

	var links []link
	for _, line := range input {
		if line == "" {
			continue
		}

		parts := strings.Split(line, ":")
		from := getID(strings.TrimSpace(parts[0]))
		for _, name := range strings.Fields(parts[1]) {
			links = append(links, link{from: from, to: getID(name)})
		}
	}

	return links, len(ids)
}
