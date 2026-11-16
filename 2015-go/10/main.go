package main

import (
	"aoc2015/utils"
	"strings"
)

func main() {
	input := utils.ReadInput()

	utils.RunPart(1, func() int { return part1(input) })
	utils.RunPart(2, func() int { return part2(input) })
}

func lookAndSay(digits string) string {
	size := len(digits)
	start := 0
	var sb strings.Builder
	for i := 0; i < size; i++ {
		digit := digits[i]
		if i != size-1 {
			if digit == digits[i+1] {
				continue
			}
		}

		//48 is ACII for 0
		sb.WriteRune(rune(48 + i - start + 1))
		sb.WriteRune(rune(digit))
		start = i + 1
	}

	return sb.String()
}

func loopLookAndSay(input string, steps int) int {
	result := input
	for range steps {
		result = lookAndSay(result)
	}

	return len(result)
}

func part1(input string) int {
	return loopLookAndSay(input, 40)
}

func part2(input string) int {
	return loopLookAndSay(input, 50)
}
