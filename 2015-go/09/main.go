package main

import (
	"aoc2015/utils"
	"math"
	"strings"
)

func main() {
	input := utils.ReadInputLines()

	utils.RunPart(1, func() int { return part1(input) })
	utils.RunPart(2, func() int { return part2(input) })
}

type Graph map[string]map[string]int

func (graph Graph) addDistance(from string, to string, distance int) {
	if graph[from] == nil {
		graph[from] = map[string]int{}
	}
	graph[from][to] = distance
}

func buildGraph(input []string) Graph {
	graph := Graph{}
	for _, line := range input {
		split := strings.Split(line, " ")
		from := split[0]
		to := split[2]
		distance := utils.ParseNumber(split[4])

		graph.addDistance(from, to, distance)
		graph.addDistance(to, from, distance)
	}

	return graph
}

func getShortestDistance(graph Graph, from string, history map[string]bool) int {
	if len(graph) == len(history) {
		return 0
	}

	var cities map[string]int
	if from == "" {
		cities = make(map[string]int, len(graph))
		for city := range graph {
			cities[city] = 0
		}
	} else {
		cities = graph[from]
	}

	shortest := math.MaxInt
	for city, distance := range cities {
		if history[city] {
			continue
		}

		history[city] = true
		fullDistance := distance + getShortestDistance(graph, city, history)
		delete(history, city)

		shortest = min(fullDistance, shortest)
	}

	return shortest
}

func part1(input []string) int {
	graph := buildGraph(input)

	shortest := getShortestDistance(graph, "", map[string]bool{})

	return shortest
}

func getLongestDistance(graph Graph, from string, history map[string]bool) int {
	if len(graph) == len(history) {
		return 0
	}

	var cities map[string]int
	if from == "" {
		cities = make(map[string]int, len(graph))
		for city := range graph {
			cities[city] = 0
		}
	} else {
		cities = graph[from]
	}

	longest := math.MinInt
	for city, distance := range cities {
		if history[city] {
			continue
		}

		history[city] = true
		fullDistance := distance + getLongestDistance(graph, city, history)
		delete(history, city)

		longest = max(fullDistance, longest)
	}

	return longest
}

func part2(input []string) int {
	graph := buildGraph(input)

	longest := getLongestDistance(graph, "", map[string]bool{})

	return longest
}
