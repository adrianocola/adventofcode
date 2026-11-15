package main

import "aoc2015/utils"

func main() {
	input := utils.ReadInputLines()

	utils.RunPart(1, func() int { return part1(input) })
	utils.RunPart(2, func() int { return part2(input) })
}

func part1(input []string) int {
	sizeCode := 0
	sizeMem := 0
	for _, line := range input {
		lineLen := len(line)
		sizeCode += lineLen
		for i := 1; i < lineLen-1; {
			c := line[i]
			if c == '\\' {
				if line[i+1] == 'x' {
					i += 4
				} else {
					i += 2
				}
			} else {
				i++
			}
			sizeMem += 1
		}
	}
	return sizeCode - sizeMem
}

func part2(input []string) int {
	sizeCode := 0
	sizeEnc := 0
	for _, line := range input {
		sizeCode += len(line)
		enc := 2
		for _, c := range line {
			if c == '"' {
				enc += 2
			} else if c == '\\' {
				enc += 2
			} else {
				enc += 1
			}
		}
		sizeEnc += enc
	}
	return sizeEnc - sizeCode
}
