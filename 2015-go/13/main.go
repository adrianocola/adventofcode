package main

import (
	"aoc2015/utils"
	"maps"
	"math"
	"slices"
	"strings"
)

func main() {
	input := utils.ReadInputLines()

	utils.RunPart(1, func() int { return part1(input) })
	utils.RunPart(2, func() int { return part2(input) })
}

type HapinessMap map[string]map[string]int

func buildHapinessMap(input []string) HapinessMap {
	hapinessMap := HapinessMap{}

	for _, line := range input {
		split := strings.Split(line, " ")
		from := split[0]
		gainOrLose := split[2]
		amount := split[3]
		to := strings.TrimSuffix(split[10], ".")

		fromMap := hapinessMap[from]
		if fromMap == nil {
			fromMap = map[string]int{}
		}
		amountInt := utils.ParseNumber(amount)
		if gainOrLose == "lose" {
			amountInt *= -1
		}
		fromMap[to] = amountInt
		hapinessMap[from] = fromMap
	}

	return hapinessMap
}

func includeMeToHapinessMap(hapinessMap HapinessMap) {
	const me = "<me>"
	meMap := map[string]int{}
	for person := range hapinessMap {
		hapinessMap[person][me] = 0
		meMap[person] = 0
	}

	hapinessMap[me] = meMap
}

func runThroughPossibilities(options []string, prefix []string, cb func(possibility []string)) {
	if len(options) == 0 {
		cb(prefix)
		return
	}

	for i, o := range options {
		nextOptions := slices.Delete(slices.Clone(options), i, i+1)
		nextPrefix := slices.Concat(prefix, []string{o})
		runThroughPossibilities(nextOptions, nextPrefix, cb)
	}
}

func calcTotalHapiness(positions []string, hapinessMap HapinessMap) int {
	total := 0
	size := len(positions)

	for i, p := range positions {
		before := positions[(i-1+size)%size]
		after := positions[(i+1)%size]

		total += hapinessMap[p][before]
		total += hapinessMap[p][after]
	}

	return total
}

func part1(input []string) int {
	hapinessMap := buildHapinessMap(input)
	people := slices.Collect(maps.Keys(hapinessMap))
	maxHapiness := math.MinInt
	runThroughPossibilities(people, []string{}, func(possibility []string) {
		maxHapiness = max(calcTotalHapiness(possibility, hapinessMap), maxHapiness)
	})

	return maxHapiness
}

func part2(input []string) int {
	hapinessMap := buildHapinessMap(input)
	includeMeToHapinessMap(hapinessMap)
	people := slices.Collect(maps.Keys(hapinessMap))
	maxHapiness := math.MinInt
	runThroughPossibilities(people, []string{}, func(possibility []string) {
		maxHapiness = max(calcTotalHapiness(possibility, hapinessMap), maxHapiness)
	})

	return maxHapiness
}
