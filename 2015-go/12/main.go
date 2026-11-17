package main

import (
	"aoc2015/utils"
	"fmt"
	"math"
	"strings"
)

func main() {
	input := utils.ReadInput()

	utils.RunPart(1, func() int { return part1(input) })
	utils.RunPart(2, func() int { return part2(input) })
}

var runeToInt = map[rune]int{
	'0': 0,
	'1': 1,
	'2': 2,
	'3': 3,
	'4': 4,
	'5': 5,
	'6': 6,
	'7': 7,
	'8': 8,
	'9': 9,
}

var red = []byte{':', '"', 'r', 'e', 'd', '"'}

func numberCounter(input string) int {
	total := 0
	number := 0
	nStart := 0
	isString := false
	for i := len(input) - 1; i >= 0; i-- {
		c := input[i]
		if c == '"' {
			isString = !isString
			continue
		}
		if isString {
			continue
		}
		if c >= '0' && c <= '9' {
			if nStart == 0 {
				nStart = i
				number = runeToInt[rune(c)]
			} else {
				number += int(math.Pow(10, float64(nStart-i))) * runeToInt[rune(c)]
			}
		} else if nStart != 0 {
			nStart = 0
			if c == '-' {
				number *= -1
			}
			total += number
		}
	}

	return total
}

func part1(input string) int {
	return numberCounter(input)
}

func checkRed(input string, start int) bool {
	for i, c := range red {
		j := i + start
		if j >= len(input) || c != input[j] {
			return false
		}
	}

	return true
}

func countObject(input string) (int, int) {
	var sb strings.Builder

	i := 1
	hasRed := false
	for ; i < len(input); i++ {
		c := input[i]
		if c == '{' {
			objTotal, objEnd := countObject(input[i:])
			fmt.Fprintf(&sb, "%d", objTotal)
			i += objEnd
			continue
		}

		sb.WriteByte(c)
		if c == '}' {
			break
		} else if checkRed(input, i) {
			hasRed = true
		}
	}

	count := 0
	if !hasRed {
		count = numberCounter(sb.String())
	}
	return count, i
}

func part2(input string) int {
	total, _ := countObject(input)

	return total
}
