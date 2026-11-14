package main

import (
	"aoc2015/utils"
	"strings"
)

func main() {
	input := utils.ReadInputLines()

	utils.RunPart(1, func() int { return part1(input) })
	utils.RunPart(2, func() int { return part2(input) })
}

func parseRange(rang string) (int, int) {
	split := strings.Split(rang, ",")
	x := utils.ParseNumber(split[0])
	y := utils.ParseNumber(split[1])

	return x, y
}

func part1(input []string) int {
	panel := [1000][1000]bool{}

	for _, line := range input {
		split := strings.Split(line, " ")
		switch split[1] {
		case "on":
			startX, startY := parseRange(split[2])
			endX, endY := parseRange(split[4])
			for x := startX; x <= endX; x++ {
				for y := startY; y <= endY; y++ {
					panel[x][y] = true
				}
			}
		case "off":
			startX, startY := parseRange(split[2])
			endX, endY := parseRange(split[4])
			for x := startX; x <= endX; x++ {
				for y := startY; y <= endY; y++ {
					panel[x][y] = false
				}
			}
		default:
			startX, startY := parseRange(split[1])
			endX, endY := parseRange(split[3])
			for x := startX; x <= endX; x++ {
				for y := startY; y <= endY; y++ {
					if panel[x][y] {
						panel[x][y] = false
					} else {
						panel[x][y] = true
					}

				}
			}
		}
	}

	on := 0
	for _, line := range panel {
		for _, light := range line {
			if light {
				on++
			}
		}
	}

	return on
}

func part2(input []string) int {
	panel := [1000][1000]int{}

	for _, line := range input {
		split := strings.Split(line, " ")
		switch split[1] {
		case "on":
			startX, startY := parseRange(split[2])
			endX, endY := parseRange(split[4])
			for x := startX; x <= endX; x++ {
				for y := startY; y <= endY; y++ {
					panel[x][y] += 1
				}
			}
		case "off":
			startX, startY := parseRange(split[2])
			endX, endY := parseRange(split[4])
			for x := startX; x <= endX; x++ {
				for y := startY; y <= endY; y++ {
					if panel[x][y] != 0 {
						panel[x][y] -= 1
					}
				}
			}
		default:
			startX, startY := parseRange(split[1])
			endX, endY := parseRange(split[3])
			for x := startX; x <= endX; x++ {
				for y := startY; y <= endY; y++ {
					panel[x][y] += 2
				}
			}
		}
	}

	on := 0
	for _, line := range panel {
		for _, light := range line {
			on += light
		}
	}

	return on
}
