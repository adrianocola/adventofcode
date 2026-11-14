package main

import (
	"aoc2015/utils"
)

func main() {
	input := utils.ReadInputLines()

	utils.RunPart(1, func() int { return part1(input) })
	utils.RunPart(2, func() int { return part2(input) })
}

func isNice1(line string) bool {
	var prev rune
	vowels := 0

	var hasDouble bool
	for _, c := range line {
		pair := string(prev) + string(c)
		if pair == "ab" || pair == "cd" || pair == "pq" || pair == "xy" {
			return false
		}
		if c == 'a' || c == 'e' || c == 'i' || c == 'o' || c == 'u' {
			vowels++
		}
		if prev == c {
			hasDouble = true
		}

		prev = c
	}

	return hasDouble && vowels >= 3
}

func part1(input []string) int {
	var nice int

	for _, line := range input {
		if isNice1(line) {
			nice++
		}
	}

	return nice
}

func isNice2(line string) bool {
	pairMap := make(map[string]int)
	var prev1 rune
	var prev2 rune

	var hasTwicePair bool
	var hasRepeatInBetween bool
	for i, c := range line {
		pair := string(prev1) + string(c)
		if !hasTwicePair {
			if pairMap[pair] == 0 {
				pairMap[pair] = i
			} else if pairMap[pair] != i-1 {
				hasTwicePair = true
			}
		}

		if !hasRepeatInBetween && c == prev2 {
			hasRepeatInBetween = true
		}

		prev2 = prev1
		prev1 = c
	}

	return hasTwicePair && hasRepeatInBetween
}

func part2(input []string) int {
	var nice int

	for _, line := range input {
		if isNice2(line) {
			nice++
		}
	}

	return nice
}
